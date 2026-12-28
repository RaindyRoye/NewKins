package comm

import (
	"testing"
)

func TestSyncPoolBufferReuse(t *testing.T) {
	// Test that buffers are properly reused from the pool
	buf1 := getBuffer()
	if buf1 == nil {
		t.Fatal("getBuffer returned nil")
	}

	// Write some data
	data := []byte("test data")
	buf1.Write(data)

	// Return to pool
	putBuffer(buf1)

	// Get another buffer - should be the same one (or a new one)
	buf2 := getBuffer()
	if buf2 == nil {
		t.Fatal("getBuffer returned nil on second call")
	}

	// Buffer should be reset
	if buf2.Len() != 0 {
		t.Errorf("Buffer was not reset, length: %d", buf2.Len())
	}

	putBuffer(buf2)
}

func TestSyncPoolLargeBufferNotPooled(t *testing.T) {
	// Test that large buffers are not returned to pool (memory leak prevention)
	buf := getBuffer()

	// Write a large amount of data (> 64KB)
	largeData := make([]byte, 100*1024) // 100KB
	buf.Write(largeData)

	// This should not pool the buffer
	putBuffer(buf)

	// Get a new buffer - should be a new one (not the large one)
	buf2 := getBuffer()
	if buf2.Cap() > 64*1024 {
		t.Errorf("Large buffer was incorrectly pooled, capacity: %d", buf2.Cap())
	}

	putBuffer(buf2)
}

func TestCacheSetWithPool(t *testing.T) {
	// Integration test placeholder - actual benchmark is in cache_benchmark_test.go
	if BCache == nil {
		t.Skip("BCache not initialized")
	}
}

// Benchmark moved to cache_benchmark_test.go
