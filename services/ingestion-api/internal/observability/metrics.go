package observability

import (
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

func nowNanos() int64 { return time.Now().UnixNano() }

// Recorder is a minimal in-process metrics collector. Thread-safe.
// Counter and histogram are both represented as float64 to keep one map.
type Recorder struct {
	mu       sync.Mutex
	counters map[string]float64
	samples  map[string][]float64
	gauges   map[string]float64
}

func NewRecorder() *Recorder {
	return &Recorder{
		counters: map[string]float64{},
		samples:  map[string][]float64{},
		gauges:   map[string]float64{},
	}
}

func (r *Recorder) Inc(name string, delta float64) {
	r.mu.Lock()
	r.counters[name] += delta
	r.mu.Unlock()
}

func (r *Recorder) SetGauge(name string, v float64) {
	r.mu.Lock()
	r.gauges[name] = v
	r.mu.Unlock()
}

func (r *Recorder) Observe(name string, v float64) {
	r.mu.Lock()
	r.samples[name] = append(r.samples[name], v)
	if len(r.samples[name]) > 4096 {
		r.samples[name] = r.samples[name][len(r.samples[name])-4096:]
	}
	r.mu.Unlock()
}

func (r *Recorder) Counter(name string) float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.counters[name]
}

func (r *Recorder) Gauge(name string) float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gauges[name]
}

func (r *Recorder) Histogram(name string) []float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]float64, len(r.samples[name]))
	copy(out, r.samples[name])
	return out
}

// Handler exposes metrics as plain text. Stable key order for diffability.
func (r *Recorder) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		r.mu.Lock()
		defer r.mu.Unlock()

		var names []string
		for k := range r.counters {
			names = append(names, k)
		}
		for k := range r.gauges {
			names = append(names, k)
		}
		for k := range r.samples {
			names = append(names, k)
		}
		sort.Strings(names)

		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		for _, n := range names {
			if v, ok := r.counters[n]; ok {
				fmt.Fprintf(w, "# TYPE %s counter\n%s %g\n", n, n, v)
			}
			if v, ok := r.gauges[n]; ok {
				fmt.Fprintf(w, "# TYPE %s gauge\n%s %g\n", n, n, v)
			}
			if s, ok := r.samples[n]; ok && len(s) > 0 {
				sum := 0.0
				for _, x := range s {
					sum += x
				}
				fmt.Fprintf(w, "# TYPE %s summary\n%s_count %d\n%s_sum %g\n",
					n, n, len(s), n, sum)
			}
		}
	})
}
