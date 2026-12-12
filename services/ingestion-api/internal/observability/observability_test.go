package observability

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecorderIncAndRead(t *testing.T) {
	r := NewRecorder()
	r.Inc("requests", 1)
	r.Inc("requests", 2)
	if r.Counter("requests") != 3 {
		t.Fatalf("counter: %v", r.Counter("requests"))
	}
}

func TestRecorderHandlerStableOrder(t *testing.T) {
	r := NewRecorder()
	r.Inc("b_metric", 1)
	r.Inc("a_metric", 1)
	r.Observe("c_dur", 5)
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	ai := strings.Index(body, "a_metric")
	bi := strings.Index(body, "b_metric")
	ci := strings.Index(body, "c_dur")
	if ai < 0 || bi < 0 || ci < 0 || !(ai < bi && bi < ci) {
		t.Fatalf("order wrong: %s", body)
	}
}

func TestTraceMiddlewareEcho(t *testing.T) {
	h := TraceMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := FromContext(r.Context()); !ok {
			t.Fatal("no trace in ctx")
		}
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Header().Get("X-Trace-Id") == "" {
		t.Fatal("missing trace id")
	}
}

func TestTraceMiddlewareHonorsClientID(t *testing.T) {
	h := TraceMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tr, _ := FromContext(r.Context())
		if tr.TraceID != "abc" {
			t.Fatalf("want abc, got %s", tr.TraceID)
		}
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Trace-Id", "abc")
	h.ServeHTTP(httptest.NewRecorder(), req)
}

func TestSpanEndRecordsDuration(t *testing.T) {
	r := NewRecorder()
	s := r.StartSpan("op")
	s.End()
	if len(r.Histogram("op.duration_ns")) != 1 {
		t.Fatalf("expected one sample")
	}
}

func TestWithTraceRoundTrip(t *testing.T) {
	tr := Trace{TraceID: "t", SpanID: "s"}
	ctx := WithTrace(context.Background(), tr)
	got, ok := FromContext(ctx)
	if !ok || got != tr {
		t.Fatalf("roundtrip: %+v %v", got, ok)
	}
}
