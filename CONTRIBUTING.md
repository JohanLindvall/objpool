# Contributing to objpool

Thanks for helping make object reuse easier to use and understand. Documentation
fixes, bug reproductions, examples, and benchmarks are useful contributions;
you do not need to start with a large code change.

Please follow our [code of conduct](CODE_OF_CONDUCT.md). Report vulnerabilities
privately as described in [SECURITY.md](SECURITY.md).

## Get started

Install Go 1.18 or newer and Git. A current stable Go release is recommended for
development; the library, tests, and examples must still compile with Go 1.18.

Fork the repository on GitHub, clone your fork, and create a branch:

```sh
git clone https://github.com/YOUR-USERNAME/objpool.git
cd objpool
git switch -c describe-your-change
go test ./...
```

The test dependencies download automatically. The library itself has no
dependencies outside the standard library.

## Find your way around

| File | Responsibility |
| --- | --- |
| `factory.go` | Shared construction, reset, and panic contracts. |
| `pool.go` | Typed wrapper around `sync.Pool`. |
| `freelist.go` | Retention across GC and the idle count limit. |
| `trim.go` | Per-object memory trimming decisions. |
| `example_test.go` | Executable documentation shown on pkg.go.dev. |
| `benchmark_test.go` | Serial and parallel reuse comparisons. |
| `docs/` | Usage and benchmark guides. |

Good first contributions include clarifying an example, reproducing a reported
bug, or adding a representative workload. Search
[existing issues](https://github.com/JohanLindvall/objpool/issues) before opening
a new one. For a larger API change, open an issue describing the use case first.
Small fixes can go straight to a pull request.

## Check your changes

With Make installed:

```sh
make fmt
make check
make lint
```

`make check` checks formatting, runs `go vet`, and runs shuffled tests with the
race detector and a **100% statement coverage** requirement. `make lint` needs
`golangci-lint` v2.14.0, the same version as CI. Install it using the
[official installation instructions](https://golangci-lint.run/docs/welcome/install/).
Run `make help` for individual targets.

Without Make, the core checks are:

```sh
gofmt -w *.go
go vet ./...
go test -race -shuffle=on -coverprofile=cover.out ./...
go tool cover -func=cover.out
golangci-lint run ./...
```

The coverage total must be 100%. The race detector requires a supported platform
and a C compiler. CI checks the Go 1.18 floor and the latest stable Go release;
if you cannot run the older toolchain locally, those CI results still need to
pass before merging.

## Preserve the contracts

- Keep shared construction and reset behavior in `factory.go`.
- Reset only recycled objects, during `Get`. Reset errors discard the object
  and build a replacement.
- Keep user callbacks outside the free list's mutex.
- Keep trimming in the caller's release path.
- Use Go 1.18-compatible syntax and APIs, including in examples and benchmarks.
- Never assume a `sync.Pool` round trip preserves identity. With `-race`,
  the runtime intentionally discards some returned objects.
- Preserve the overflow-safe comparison in `RatchetTrim`.

Add regression coverage for behavior changes and executable examples for new
public usage. For performance changes, include before/after measurements using
the [benchmark guide](docs/benchmarks.md). Documentation-only changes do not
need new unit tests.

## Open a pull request

Explain the problem, the resulting behavior, and how you checked it. Link a
related issue when there is one, keep the change focused, and update user-facing
documentation when behavior changes. Mark work in progress as a draft.

CI runs on pull requests, including forks. Maintainers may ask for revisions;
discussion should focus on the code and the use case.

## Releases

A passing push to `main` automatically creates the next patch version tag.
Minor and major version changes are deliberate maintainer actions. Contributors
should leave version tags to the maintainer.
