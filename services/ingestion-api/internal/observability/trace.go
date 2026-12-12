package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
)

type traceKey struct{}

type Trace struct {
	TraceID string
	SpanID  string
}

func NewTrace() Trace {
	return Trace{TraceID: randHex(16), SpanID: randHex(8)}
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func FromContext(ctx context.Context) (Trace, bool) {
	t, ok := ctx.Value(traceKey{}).(Trace)
	return t, ok
}

func WithTrace(ctx context.Context, t Trace) context.Context {
	return context.WithValue(ctx, traceKey{}, t)
}

// TraceMiddleware attaches a Trace to the context and echoes it via
// X-Trace-Id. If the client sends X-Trace-Id it is honored as the trace id
// (span id is always regenerated).
func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Trace-Id")
		if id == "" {
			id = randHex(16)
		}
		t := Trace{TraceID: id, SpanID: randHex(8)}
		w.Header().Set("X-Trace-Id", t.TraceID)
		w.Header().Set("X-Span-Id", t.SpanID)
		next.ServeHTTP(w, r.WithContext(WithTrace(r.Context(), t)))
	})
}

// Span is a tiny wrapper to time a block and record it into a Recorder.
type Span struct {
	name  string
	start int64
	rec   *Recorder
	once  sync.Once
}

func (r *Recorder) StartSpan(name string) *Span {
	return &Span{name: name, start: nowNanos(), rec: r}
}

func (s *Span) End() {
	s.once.Do(func() {
		if s.rec != nil {
			s.rec.Observe(s.name+".duration_ns", float64(nowNanos()-s.start))
		}
	})
}
