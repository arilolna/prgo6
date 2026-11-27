// Package metrics збирає системні показники Go-процесу та віддає їх через SSE.
package metrics

import (
	"math"
	"runtime"
	"time"
)

// Snapshot — один «знімок» метрик.
type Snapshot struct {
	Time       string  `json:"time"`
	Goroutines int     `json:"goroutines"`
	AllocMB    float64 `json:"alloc_mb"`
}

// Collect читає поточну кількість горутин та обсяг виділеної пам'яті.
func Collect() Snapshot {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return Snapshot{
		Time:       time.Now().Format(time.RFC3339),
		Goroutines: runtime.NumGoroutine(),
		AllocMB:    math.Round(float64(ms.Alloc)/1024/1024*100) / 100,
	}
}
