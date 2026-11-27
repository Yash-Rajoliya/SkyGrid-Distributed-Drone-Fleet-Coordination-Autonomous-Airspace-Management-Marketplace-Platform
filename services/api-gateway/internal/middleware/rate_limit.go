package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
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
	if strings.TrimSpace(key) == "" {
		key = "fallback:unknown"
	}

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
		if err := r.Context().Err(); err != nil {
			writeContextError(w, err)
			return
		}

		if limiter == nil {
			next.ServeHTTP(w, r)
			return
		}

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
	clientIP := extractClientIP(r)

	if claims, ok := ClaimsFromContext(r.Context()); ok &&
		claims != nil {
		tenant := strings.TrimSpace(claims.TenantID)
		subject := strings.TrimSpace(claims.Subject)
		if tenant != "" && subject != "" {
			return "tenant:" + tenant + ":subject:" + subject
		}
	}

	if tenantHeader := strings.TrimSpace(r.Header.Get("X-Tenant-ID")); tenantHeader != "" {
		return "unauth_tenant:" + tenantHeader + ":ip:" + clientIP
	}

	return "anonymous:ip:" + clientIP
}

func extractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		candidate := strings.TrimSpace(parts[0])
		if ip := net.ParseIP(candidate); ip != nil {
			return ip.String()
		}
	}

	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		if ip := net.ParseIP(xrip); ip != nil {
			return ip.String()
		}
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		if ip := net.ParseIP(host); ip != nil {
			return ip.String()
		}
		return host
	}

	return strings.TrimSpace(r.RemoteAddr)
}