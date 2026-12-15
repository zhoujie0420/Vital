package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateBucket struct {
	count   int
	resetAt time.Time
}

// RateLimiter 轻量级线程安全内存限流器（固定时间窗口 + 懒清理）
type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]*rateBucket
	lastGC  time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	if limit <= 0 {
		limit = 20
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string]*rateBucket),
		lastGC:  time.Now(),
	}
}

// Allow 判断某个 key 当前是否允许通过，并返回剩余配额与重置秒数
func (rl *RateLimiter) Allow(key string, now time.Time) (allowed bool, remaining int, retryAfterSec int) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastGC) > rl.window*2 {
		for k, b := range rl.buckets {
			if !now.Before(b.resetAt) {
				delete(rl.buckets, k)
			}
		}
		rl.lastGC = now
	}

	b, ok := rl.buckets[key]
	if !ok || !now.Before(b.resetAt) {
		rl.buckets[key] = &rateBucket{
			count:   1,
			resetAt: now.Add(rl.window),
		}
		return true, rl.limit - 1, 0
	}

	if b.count >= rl.limit {
		retry := int(b.resetAt.Sub(now).Seconds())
		if retry < 1 {
			retry = 1
		}
		return false, 0, retry
	}

	b.count++
	return true, rl.limit - b.count, 0
}

// RateLimitByIP 基于客户端 IP 的 Gin 限流中间件（适用于登录/注册等公开接口）
func RateLimitByIP(limit int, window time.Duration) gin.HandlerFunc {
	limiter := NewRateLimiter(limit, window)
	return func(c *gin.Context) {
		key := "ip:" + c.ClientIP()
		allowed, _, retry := limiter.Allow(key, time.Now())
		if !allowed {
			c.Header("Retry-After", fmt.Sprintf("%d", retry))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RateLimitByUserOrIP 基于登录用户 ID（降级 IP）的 Gin 限流中间件（适用于 AI 识别/点评等高成本接口）
func RateLimitByUserOrIP(limit int, window time.Duration) gin.HandlerFunc {
	limiter := NewRateLimiter(limit, window)
	return func(c *gin.Context) {
		key := "ip:" + c.ClientIP()
		if uid := c.GetUint("user_id"); uid > 0 {
			key = fmt.Sprintf("uid:%d", uid)
		}
		allowed, _, retry := limiter.Allow(key, time.Now())
		if !allowed {
			c.Header("Retry-After", fmt.Sprintf("%d", retry))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "操作过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
