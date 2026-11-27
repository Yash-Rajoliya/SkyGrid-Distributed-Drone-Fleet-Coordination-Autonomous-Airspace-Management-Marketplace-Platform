package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

type bucket struct {
	tokens     float64
	lastRefill time.Time
}

type RateLimiter struct {
	mu sync.Mutex

	rate  float64
	burst float64

	buckets map[string]*bucket
}

func NewRateLimiter(
	ratePerSecond int,
	burst int,
) *RateLimiter {
	if ratePerSecond <= 0 {
		ratePerSecond = 1
	}

	if burst <= 0 {
		burst = ratePerSecond
	}

	return &RateLimiter{
		rate:    float64(ratePerSecond),
		burst:   float64(burst),
		buckets: make(map[string]*bucket),
	}
}

func (l *RateLimiter) Allow(key string) bool {
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]

	if !ok {
		l.buckets[key] = &bucket{
			tokens:     l.burst - 1,
			lastRefill: now,
		}
		return true
	}

	elapsed := now.Sub(b.lastRefill).Seconds()

	if elapsed > 0 {
		b.tokens += elapsed * l.rate

		if b.tokens > l.burst {
			b.tokens = l.burst
		}

		b.lastRefill = now
	}

	if b.tokens < 1 {
		return false
	}

	b.tokens--

	return true
}

func RateLimit(
	limiter *RateLimiter,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		key := rateLimitKey(r)

		if !limiter.Allow(key) {
			w.Header().Set("Retry-After", "1")
			w.Header().Set(
				"X-RateLimit-Limit",
				strconv.Itoa(int(limiter.rate)),
			)

			writeJSONError(
				w,
				http.StatusTooManyRequests,
				"rate limit exceeded",
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func rateLimitKey(r *http.Request) string {
	if claims, ok := ClaimsFromContext(r.Context()); ok &&
		claims != nil {
		return "tenant:" + claims.TenantID +
			":subject:" + claims.Subject
	}

	return "anonymous:" + r.RemoteAddr
}