package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// DefaultRateLimitPerSecond is the default API rate limit (requests per second).
const DefaultRateLimitPerSecond = 1000

// RateLimiter implements a thread-safe token bucket rate limiter.
type RateLimiter struct {
	mu      sync.Mutex
	rate    float64
	burst   float64
	tokens  float64
	last    time.Time
	nowFunc func() time.Time
}

// NewRateLimiter creates a token bucket limiter allowing requestsPerSecond
// requests per second with the given burst capacity. Non-positive
// requestsPerSecond defaults to DefaultRateLimitPerSecond; non-positive burst
// defaults to requestsPerSecond.
func NewRateLimiter(requestsPerSecond, burst int) *RateLimiter {
	if requestsPerSecond <= 0 {
		requestsPerSecond = DefaultRateLimitPerSecond
	}
	if burst <= 0 {
		burst = requestsPerSecond
	}

	now := time.Now()
	return &RateLimiter{
		rate:    float64(requestsPerSecond),
		burst:   float64(burst),
		tokens:  float64(burst),
		last:    now,
		nowFunc: time.Now,
	}
}

// Allow reports whether one request may proceed at the current time. When
// rejected, the returned duration estimates how long until a token becomes
// available.
func (l *RateLimiter) Allow() (bool, time.Duration) {
	return l.AllowAt(l.nowFunc())
}

// AllowAt reports whether one request may proceed at timestamp now.
func (l *RateLimiter) AllowAt(now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.After(l.last) {
		elapsed := now.Sub(l.last).Seconds()
		l.tokens += elapsed * l.rate
		if l.tokens > l.burst {
			l.tokens = l.burst
		}
		l.last = now
	}

	if l.tokens >= 1.0 {
		l.tokens -= 1.0
		return true, 0
	}

	deficit := 1.0 - l.tokens
	wait := time.Duration(deficit / l.rate * float64(time.Second))
	if wait < 0 {
		wait = 0
	}
	return false, wait
}

// Middleware returns a Gin middleware backed by this RateLimiter.
func (l *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, wait := l.Allow()
		if !allowed {
			retryAfter := int(math.Ceil(wait.Seconds()))
			if retryAfter < 1 {
				retryAfter = 1
			}
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

// RateLimit creates a Gin middleware enforcing requestsPerSecond with the given
// burst size. Non-positive values fall back to the default.
func RateLimit(requestsPerSecond, burst int) gin.HandlerFunc {
	return NewRateLimiter(requestsPerSecond, burst).Middleware()
}
