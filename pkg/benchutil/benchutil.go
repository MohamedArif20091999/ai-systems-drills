// Package benchutil holds small helpers shared by the drill benchmarks.
package benchutil

import "time"

// OpsPerSec returns the throughput for ops completed in elapsed.
// It returns 0 when elapsed is not positive.
func OpsPerSec(ops int64, elapsed time.Duration) float64 {
	if elapsed <= 0 {
		return 0
	}
	return float64(ops) / elapsed.Seconds()
}
