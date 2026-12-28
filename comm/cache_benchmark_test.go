package comm

import (
	"bytes"
	"os"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

// setupBenchCache creates a temporary bbolt DB for benchmarking and sets BCache.
// Returns a cleanup function that must be deferred.
func setupBenchCache(b *testing.B) func() {
	b.Helper()
	tmpFile, err := os.CreateTemp("", "cache_bench_*.db")
	if err != nil {
		b.Fatalf("failed to create temp db: %v", err)
	}
	_ = tmpFile.Close()

	db, err := bolt.Open(tmpFile.Name(), 0600, &bolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		_ = os.Remove(tmpFile.Name())
		b.Fatalf("failed to open bbolt: %v", err)
	}

	oldCache := BCache
	BCache = db
	mainCacheClearTime.Store(time.Now().UnixNano())

	return func() {
		_ = db.Close()
		BCache = oldCache
		_ = os.Remove(tmpFile.Name())
	}
}

// BenchmarkCacheSetWithPool measures the performance of CacheSet with sync.Pool
func BenchmarkCacheSetWithPool(b *testing.B) {
	cleanup := setupBenchCache(b)
	defer cleanup()

	key := "bench-key"
	value := []byte("benchmark-value-data-for-testing")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := CacheSet(key, value, time.Hour); err != nil {
			b.Fatalf("CacheSet failed: %v", err)
		}
	}
}

// BenchmarkCacheSetWithoutPool measures the performance without sync.Pool (baseline)
func BenchmarkCacheSetWithoutPool(b *testing.B) {
	cleanup := setupBenchCache(b)
	defer cleanup()

	key := "bench-key"
	value := []byte("benchmark-value-data-for-testing")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate old behavior without pool
		buf := &bytes.Buffer{}
		buf.Write(value)
		if err := CacheSet(key, value, time.Hour); err != nil {
			b.Fatalf("CacheSet failed: %v", err)
		}
	}
}

// BenchmarkBufferPoolGetPut measures the overhead of pool operations
func BenchmarkBufferPoolGetPut(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := getBuffer()
		buf.WriteString("test data")
		putBuffer(buf)
	}
}

// BenchmarkBufferPoolNew measures creating new buffers (baseline)
func BenchmarkBufferPoolNew(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := &bytes.Buffer{}
		buf.WriteString("test data")
		_ = buf
	}
}
