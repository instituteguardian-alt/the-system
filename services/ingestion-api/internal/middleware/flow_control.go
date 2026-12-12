package middleware

import (
	"net/http"
	"sync/atomic"
)

// FlowController bounds concurrent in-flight requests. When the limit is
// reached, new requests get 503 with a Retry-After so clients back off rather
// than pile up. This is the I3 backpressure contract's server-side half.
type FlowController struct {
	inFlight atomic.Int64
	limit    int64
}

func NewFlowController(limit int64) *FlowController {
	return &FlowController{limit: limit}
}

func (f *FlowController) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cur := f.inFlight.Add(1)
			defer f.inFlight.Add(-1)
			if cur > f.limit {
				w.Header().Set("Retry-After", "1")
				http.Error(w, "server busy", http.StatusServiceUnavailable)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (f *FlowController) InFlight() int64 {
	return f.inFlight.Load()
}
