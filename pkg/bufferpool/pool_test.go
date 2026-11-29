package bufferpool

import (
	"sync"
	"testing"
)

func TestPool_Get_ReturnsValidBuffer(t *testing.T) {
	p := New(1024)
	buf := p.Get()
	if buf == nil {
		t.Fatal("Get() returned nil")
	}
	if len(*buf) != 1024 {
		t.Errorf("buffer length = %d, want 1024", len(*buf))
	}
}

func TestPool_PutAndGet_ReusesBuffer(t *testing.T) {
	p := New(1024)
	buf1 := p.Get()

	// Write something to identify the buffer
	(*buf1)[0] = 42
	p.Put(buf1)

	// Get again - should reuse the same buffer
	buf2 := p.Get()
	if (*buf2)[0] != 42 {
		t.Error("buffer was not reused")
	}
}

func TestPool_Put_Nil(t *testing.T) {
	p := New(1024)
	// Should not panic
	p.Put(nil)
}

func TestPool_Concurrent(t *testing.T) {
	p := New(1024)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := p.Get()
			if buf == nil {
				t.Error("Get() returned nil")
				return
			}
			// Use the buffer
			(*buf)[0] = 1
			p.Put(buf)
		}()
	}

	wg.Wait()
}

func TestDefaultPools_NotNil(t *testing.T) {
	if DefaultPool == nil {
		t.Error("DefaultPool is nil")
	}
	if LogPool == nil {
		t.Error("LogPool is nil")
	}
	if LargePool == nil {
		t.Error("LargePool is nil")
	}
}

func TestDefaultPool_Size(t *testing.T) {
	buf := DefaultPool.Get()
	if len(*buf) != 10240 {
		t.Errorf("DefaultPool buffer size = %d, want 10240", len(*buf))
	}
	DefaultPool.Put(buf)
}

func TestLogPool_Size(t *testing.T) {
	buf := LogPool.Get()
	if len(*buf) != 5120 {
		t.Errorf("LogPool buffer size = %d, want 5120", len(*buf))
	}
	LogPool.Put(buf)
}

func TestLargePool_Size(t *testing.T) {
	buf := LargePool.Get()
	if len(*buf) != 32768 {
		t.Errorf("LargePool buffer size = %d, want 32768", len(*buf))
	}
	LargePool.Put(buf)
}

func BenchmarkPool_GetPut(b *testing.B) {
	p := New(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := p.Get()
		p.Put(buf)
	}
}

func BenchmarkPool_Parallel(b *testing.B) {
	p := New(1024)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			buf := p.Get()
			p.Put(buf)
		}
	})
}
