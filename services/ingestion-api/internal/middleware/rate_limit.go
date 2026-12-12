package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

// TokenBucket is a single-bucket limiter keyed by caller identity. It is
// deliberately simple: one bucket per key, refilled linearly, no distributed
// coordination. Multi-replica deployments need a shared store; that is a
// separate concern (Redis) wired in deployment, not here.
type TokenBucket struct {
	mu       sync.Mutex
	capacity float64
	refill   float64 // tokens per second
	buckets  map[string]*bucketState
	now      func() time.Time
}

type bucketState struct {
	tokens float64
	last   time.Time
}

func NewTokenBucket(capacity int, refillPerSecond float64) *TokenBucket {
	return &TokenBucket{
		capacity: float64(capacity),
		refill:   refillPerSecond,
		buckets:  make(map[string]*bucketState),
		now:      time.Now,
	}
}

func (b *TokenBucket) allow(key string) (ok bool, remaining int, retryAfter time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := b.now()
	st, exists := b.buckets[key]
	if !exists {
		st = &bucketState{tokens: b.capacity, last: now}
		b.buckets[key] = st
	}
	elapsed := now.Sub(st.last).Seconds()
	if elapsed > 0 {
		st.tokens = minF(b.capacity, st.tokens+elapsed*b.refill)
		st.last = now
	}
	if st.tokens >= 1 {
		st.tokens -= 1
		return true, int(st.tokens), 0
	}
	deficit := 1 - st.tokens
	wait := time.Duration(deficit / b.refill * float64(time.Second))
	return false, 0, wait
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// RateLimit applies a per-actor token bucket. Unauthenticated requests are
// rejected upstream by Auth; here we key on actor ID.
func RateLimit(b *TokenBucket) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			a, ok := ActorFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			ok, remaining, retry := b.allow(a.ID.String())
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			if !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
				http.Error(w, "rate limited", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
