package objpool_test

import (
	"bytes"
	"fmt"
	"sync"
	"testing"

	"github.com/JohanLindvall/objpool"
)

func BenchmarkBuffer(b *testing.B) {
	benchmarkBuffers(b, false)
}

func BenchmarkBufferParallel(b *testing.B) {
	benchmarkBuffers(b, true)
}

// Every case writes the same payload through the same callback harness. The
// pooled cases keep capacity and reset on Get; Allocate starts empty each time.
// These measure steady reuse, not retention across forced garbage collections.
func benchmarkBuffers(b *testing.B, parallel bool) {
	for _, size := range []int{1 << 10, 64 << 10} {
		b.Run(fmt.Sprintf("%dKiB", size>>10), func(b *testing.B) {
			payload := bytes.Repeat([]byte{'x'}, size)
			newBuffer := func() *bytes.Buffer { return new(bytes.Buffer) }
			resetBuffer := func(buf *bytes.Buffer) error {
				buf.Reset()
				return nil
			}

			cases := []struct {
				name  string
				setup func() (func() *bytes.Buffer, func(*bytes.Buffer))
			}{
				{
					name: "Allocate",
					setup: func() (func() *bytes.Buffer, func(*bytes.Buffer)) {
						return newBuffer, func(*bytes.Buffer) {}
					},
				},
				{
					name: "SyncPool",
					setup: func() (func() *bytes.Buffer, func(*bytes.Buffer)) {
						pool := &sync.Pool{New: func() interface{} { return newBuffer() }}
						return func() *bytes.Buffer {
							buf := pool.Get().(*bytes.Buffer)
							buf.Reset()
							return buf
						}, func(buf *bytes.Buffer) { pool.Put(buf) }
					},
				},
				{
					name: "Pool",
					setup: func() (func() *bytes.Buffer, func(*bytes.Buffer)) {
						pool := objpool.New(newBuffer, resetBuffer)
						return pool.Get, pool.Put
					},
				},
				{
					name: "FreeList",
					setup: func() (func() *bytes.Buffer, func(*bytes.Buffer)) {
						pool := objpool.NewFreeList(0, newBuffer, resetBuffer)
						return pool.Get, pool.Put
					},
				},
			}

			for _, tc := range cases {
				b.Run(tc.name, func(b *testing.B) {
					get, put := tc.setup()
					b.ReportAllocs()
					b.SetBytes(int64(size))
					b.ResetTimer()

					run := func() {
						buf := get()
						_, _ = buf.Write(payload)
						put(buf)
					}
					if parallel {
						b.RunParallel(func(pb *testing.PB) {
							for pb.Next() {
								run()
							}
						})
					} else {
						for i := 0; i < b.N; i++ {
							run()
						}
					}
				})
			}
		})
	}
}
