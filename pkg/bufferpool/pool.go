// Package bufferpool provides a sync.Pool-backed byte buffer pool for reducing
// GC pressure in hot paths that allocate fixed-size buffers.
package bufferpool

import "sync"

// Pool is a generic byte slice pool backed by sync.Pool.
type Pool struct {
	pool sync.Pool
	size int
}

// New creates a new buffer pool that allocates byte slices of the given size.
func New(size int) *Pool {
	return &Pool{
		size: size,
		pool: sync.Pool{
			New: func() any {
				buf := make([]byte, size)
				return &buf
			},
		},
	}
}

// Get retrieves a buffer from the pool. The returned pointer points to a byte slice.
func (p *Pool) Get() *[]byte {
	return p.pool.Get().(*[]byte)
}

// Put returns a buffer to the pool for reuse.
func (p *Pool) Put(buf *[]byte) {
	if buf == nil {
		return
	}
	p.pool.Put(buf)
}

// Common buffer pools for different use cases
var (
	// DefaultPool is a 10KB buffer pool suitable for file streaming and network I/O
	DefaultPool = New(10240)

	// LogPool is a 5KB buffer pool optimized for log reading
	LogPool = New(5120)

	// LargePool is a 32KB buffer pool for large file transfers
	LargePool = New(32768)
)
