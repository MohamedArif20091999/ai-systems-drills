package benchutil

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestSmoke counts from several goroutines so that `make race` has real
// concurrent access to check.
func TestSmoke(t *testing.T) {
	const workers, perWorker = 8, 100

	var ops atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range perWorker {
				ops.Add(1)
			}
		}()
	}
	wg.Wait()

	if got, want := OpsPerSec(ops.Load(), 2*time.Second), 400.0; got != want {
		t.Fatalf("OpsPerSec = %v, want %v", got, want)
	}
	if got := OpsPerSec(1, 0); got != 0 {
		t.Fatalf("OpsPerSec with zero elapsed = %v, want 0", got)
	}
}
