# Benchmarking objpool

[Back to the README](../README.md) · [Benchmark source](../benchmark_test.go)

Pooling trades allocation and initialization work for synchronization and
retained memory. Measure a workload close to your application before choosing a
pool or changing its idle limit.

## Run the comparisons

From the repository root:

```sh
go test -run '^$' -bench . -benchmem ./...
```

For repeated samples at two concurrency levels:

```sh
go test -run '^$' -bench . -benchmem -count=5 -cpu=1,4 ./...
```

The suite writes 1 KiB and 64 KiB payloads into a `bytes.Buffer` using four
strategies:

| Case | What each operation does |
| --- | --- |
| `Allocate` | Create a buffer, write the payload, and discard it. |
| `SyncPool` | Get a buffer from `sync.Pool`, reset it, write, and return it. |
| `Pool` | Get a buffer from `objpool.Pool`, write, and return it; `Get` resets recycled buffers. |
| `FreeList` | The same workload using an uncapped `objpool.FreeList`. |

`BenchmarkBuffer` runs serially. `BenchmarkBufferParallel` shares one pool
between workers using `testing.B.RunParallel`. Every case uses the same callback
harness, so callback overhead is included. Construction of the pool is outside
the timer; initial buffer allocations are included and amortized over the run.

## Read the results

- `ns/op`: average time per operation; lower is better for this workload.
- `MB/s`: payload throughput, including the copy into the buffer.
- `B/op`: bytes allocated per operation, not live or retained heap size.
- `allocs/op`: average allocation count per operation.

Do not add `-race` to timing comparisons. The race detector adds overhead and
changes `sync.Pool` retention behavior. Use it for correctness checks instead.

These benchmarks exercise frequent reuse. They do not force collections
between uses, simulate bursty requests, measure trimming, or report how much
memory sits idle. A free list can reduce rebuilding across GC while incurring
mutex contention and retaining more memory. A small object that stays on the
stack in a real application may also be cheaper than this allocation baseline,
whose objects pass through callbacks.

The deterministic retention check is
`go test -run '^Test_unit_FreeList_SurvivesGC$' -v`. For application memory
behavior, profile the real workload and inspect live heap as well as allocation
volume.

## Compare a change

Run the same benchmark source on the baseline and candidate revisions, using
the same machine, Go version, and command:

```sh
# On the baseline revision:
go test -run '^$' -bench . -benchmem -count=10 -cpu=1,4 ./... > /tmp/objpool-before.txt

# On the candidate revision:
go test -run '^$' -bench . -benchmem -count=10 -cpu=1,4 ./... > /tmp/objpool-after.txt

# With benchstat installed:
benchstat /tmp/objpool-before.txt /tmp/objpool-after.txt
```

See the official [benchstat documentation](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat)
for installation and interpretation. Include the raw output, `go version`,
operating system, CPU, and any `GOGC` or `GOMEMLIMIT` settings with performance
reports. Repeat measurements on a quiet machine before attributing a small
difference to a code change.
