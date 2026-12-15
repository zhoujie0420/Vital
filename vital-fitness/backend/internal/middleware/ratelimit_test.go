package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterWindowAndReset(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)
	base := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	if ok, rem, _ := rl.Allow("u1", base); !ok || rem != 1 {
		t.Fatalf("1st allow failed: ok=%v rem=%d", ok, rem)
	}
	if ok, rem, _ := rl.Allow("u1", base.Add(10*time.Second)); !ok || rem != 0 {
		t.Fatalf("2nd allow failed: ok=%v rem=%d", ok, rem)
	}
	if ok, _, retry := rl.Allow("u1", base.Add(20*time.Second)); ok || retry <= 0 {
		t.Fatalf("3rd should be blocked, got ok=%v retry=%d", ok, retry)
	}
	// Different key unaffected
	if ok, _, _ := rl.Allow("u2", base.Add(20*time.Second)); !ok {
		t.Fatalf("independent key u2 should pass")
	}
	// After window expires, u1 passes again
	if ok, _, _ := rl.Allow("u1", base.Add(61*time.Second)); !ok {
		t.Fatalf("u1 should pass after window reset")
	}
}

func TestRateLimitByIPMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/ping", RateLimitByIP(2, time.Minute), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.RemoteAddr = "1.2.3.4:1234"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("req %d expected 200, got %d", i+1, w.Code)
		}
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd req expected 429, got %d", w.Code)
	}
}
