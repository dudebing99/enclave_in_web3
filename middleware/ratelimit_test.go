package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterDefaults(t *testing.T) {
	limiter := NewRateLimiter(0, 0)
	now := time.Unix(1700000000, 0)

	for i := 0; i < DefaultRateLimitPerSecond; i++ {
		allowed, wait := limiter.AllowAt(now)
		if !allowed {
			t.Fatalf("request %d/%d unexpectedly rejected (wait=%v)", i+1, DefaultRateLimitPerSecond, wait)
		}
	}

	allowed, wait := limiter.AllowAt(now)
	if allowed {
		t.Fatalf("request %d unexpectedly allowed; default limit should be %d/s", DefaultRateLimitPerSecond+1, DefaultRateLimitPerSecond)
	}
	if wait <= 0 {
		t.Fatalf("expected positive retry wait when rate limit exceeded, got %v", wait)
	}
}

func TestRateLimiterRefillAndCap(t *testing.T) {
	limiter := NewRateLimiter(10, 2)
	t0 := time.Unix(1700000000, 0)
	limiter.last = t0

	if allowed, _ := limiter.AllowAt(t0); !allowed {
		t.Fatal("1st burst request should succeed")
	}
	if allowed, _ := limiter.AllowAt(t0); !allowed {
		t.Fatal("2nd burst request should succeed")
	}

	allowed, wait := limiter.AllowAt(t0)
	if allowed {
		t.Fatal("3rd immediate request should be rejected")
	}
	if wait != 100*time.Millisecond {
		t.Fatalf("wait = %v, want 100ms", wait)
	}

	// Halfway to the next token: still rejected.
	if allowed, wait := limiter.AllowAt(t0.Add(50 * time.Millisecond)); allowed || wait != 50*time.Millisecond {
		t.Fatalf("at +50ms: allowed=%v wait=%v, want allowed=false wait=50ms", allowed, wait)
	}

	// At +100ms one token has refilled.
	if allowed, _ := limiter.AllowAt(t0.Add(100 * time.Millisecond)); !allowed {
		t.Fatal("request at +100ms should succeed")
	}
	if allowed, _ := limiter.AllowAt(t0.Add(100 * time.Millisecond)); allowed {
		t.Fatal("second request at +100ms should be rejected")
	}

	// Clock moving backwards should not refill or panic.
	if allowed, _ := limiter.AllowAt(t0.Add(50 * time.Millisecond)); allowed {
		t.Fatal("request with backward timestamp should not gain tokens")
	}

	// Long idle period should cap tokens at burst (2), not accumulate unboundedly.
	tIdle := t0.Add(10 * time.Second)
	for i := 0; i < 2; i++ {
		if allowed, _ := limiter.AllowAt(tIdle); !allowed {
			t.Fatalf("post-idle burst request %d should succeed", i+1)
		}
	}
	if allowed, _ := limiter.AllowAt(tIdle); allowed {
		t.Fatal("tokens exceeded burst cap after idle period")
	}
}

func TestRateLimiterConcurrency(t *testing.T) {
	limiter := NewRateLimiter(1000, 50)
	now := time.Unix(1700000000, 0)
	limiter.last = now
	limiter.nowFunc = func() time.Time { return now }

	const workers = 16
	const requestsPerWorker = 20
	var allowedCount atomic.Int32
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := 0; i < requestsPerWorker; i++ {
				if ok, _ := limiter.Allow(); ok {
					allowedCount.Add(1)
				}
			}
		}()
	}
	wg.Wait()

	if got := allowedCount.Load(); got != 50 {
		t.Fatalf("concurrent allowed requests = %d, want 50", got)
	}
}

func TestRateLimitMiddlewareHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	now := time.Unix(1700000000, 0)
	limiter := NewRateLimiter(2, 2)
	limiter.last = now
	limiter.nowFunc = func() time.Time { return now }

	var handlerCalls int
	r := gin.New()
	r.Use(limiter.Middleware())
	r.GET("/api/health", func(c *gin.Context) {
		handlerCalls++
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i+1, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd request status = %d, want 429", rec.Code)
	}
	retryAfter, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || retryAfter < 1 {
		t.Fatalf("Retry-After header = %q, want integer >= 1", rec.Header().Get("Retry-After"))
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal 429 body: %v (%s)", err, rec.Body.String())
	}
	if body["error"] != "rate limit exceeded" {
		t.Fatalf("429 error body = %q, want %q", body["error"], "rate limit exceeded")
	}
	if handlerCalls != 2 {
		t.Fatalf("downstream handler called %d times, want 2", handlerCalls)
	}

	// Advancing time refills tokens and lets requests succeed again.
	now = now.Add(time.Second)
	req = httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("request after refill status = %d, want 200", rec.Code)
	}
}
