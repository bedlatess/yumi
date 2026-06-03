package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/auth"
	"github.com/yumi/server/model"
)

// resolveAPIToken pulls the API token from header (X-API-Token, Bearer ym_...)
// or `?token=` query, validates it, and stashes it in the gin context under
// "token" / "token_obj" so downstream middleware can reuse the lookup.
func resolveAPIToken(c *gin.Context, authService *auth.Service) (*model.Token, bool) {
	if existing, ok := c.Get("token"); ok {
		if t, ok := existing.(*model.Token); ok {
			return t, true
		}
	}
	tokenStr := c.GetHeader("X-API-Token")
	if tokenStr == "" {
		if h := c.GetHeader("Authorization"); len(h) > 7 && h[:7] == "Bearer " {
			candidate := h[7:]
			// Only treat as API token if it has the ym_ prefix; JWTs go through JWTAuth.
			if len(candidate) > 3 && candidate[:3] == "ym_" {
				tokenStr = candidate
			}
		}
	}
	if tokenStr == "" {
		tokenStr = c.Query("token")
	}
	if tokenStr == "" {
		return nil, false
	}
	t, err := authService.ValidateAPIToken(tokenStr)
	if err != nil {
		return nil, false
	}
	c.Set("token", t)
	c.Set("token_obj", t)
	return t, true
}

// CapabilityAuth requires a valid API token AND the named capability.
// Use this on routes that must be protected by fine-grained scopes (the
// successor to APITokenAuth's "full"/"restricted" coarse flag).
func CapabilityAuth(authService *auth.Service, cap string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := resolveAPIToken(c, authService)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or missing api token"})
			return
		}
		if !token.HasCapability(cap) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":               "insufficient capability",
				"required_capability": cap,
			})
			return
		}
		c.Next()
	}
}

// RequireCapability is meant to chain AFTER an auth middleware that already
// stored *model.Token under "token". It does not perform the lookup itself.
func RequireCapability(cap string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := c.Get("token")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no token in context"})
			return
		}
		token, ok := raw.(*model.Token)
		if !ok || token == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token context"})
			return
		}
		if !token.HasCapability(cap) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":               "insufficient capability",
				"required_capability": cap,
			})
			return
		}
		c.Next()
	}
}

// --- Per-token rate limiting (in-memory token bucket, token_id keyed) ---

type tokenBucket struct {
	tokens     float64
	lastRefill time.Time
}

type rateLimiter struct {
	mu       sync.Mutex
	buckets  map[int64]*tokenBucket
	rate     float64 // tokens added per second
	capacity float64
}

func newRateLimiter(perMinute int, burst int) *rateLimiter {
	if perMinute <= 0 {
		perMinute = 600
	}
	if burst <= 0 {
		burst = perMinute
	}
	return &rateLimiter{
		buckets:  make(map[int64]*tokenBucket),
		rate:     float64(perMinute) / 60.0,
		capacity: float64(burst),
	}
}

func (rl *rateLimiter) allow(tokenID int64) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	b, ok := rl.buckets[tokenID]
	if !ok {
		b = &tokenBucket{tokens: rl.capacity, lastRefill: now}
		rl.buckets[tokenID] = b
	}
	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * rl.rate
		if b.tokens > rl.capacity {
			b.tokens = rl.capacity
		}
		b.lastRefill = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// RateLimitByToken applies a per-API-token rate limit using a simple in-memory
// token bucket. anonymousPerMinute / burst are used when no token is in
// context (i.e. unauthenticated public-page hits) keyed by remote IP hash.
//
// perMinute = sustained rate, burst = bucket capacity. Anonymous traffic
// shares a separate (cheaper) bucket map keyed by the request IP.
func RateLimitByToken(perMinute, burst int) gin.HandlerFunc {
	rl := newRateLimiter(perMinute, burst)
	anonRL := newRateLimiter(perMinute/4, burst/4)
	return func(c *gin.Context) {
		var key int64
		if raw, ok := c.Get("token"); ok {
			if t, ok := raw.(*model.Token); ok && t != nil {
				key = t.ID
			}
		}
		var allowed bool
		if key > 0 {
			allowed = rl.allow(key)
		} else {
			// Anonymous: derive a stable int64 from the client IP.
			allowed = anonRL.allow(hashIP(c.ClientIP()))
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

// hashIP reduces an IPv4/IPv6 string to a stable int64 bucket key.
// FNV-1a 64-bit, inlined to avoid pulling hash/fnv into middleware.
func hashIP(ip string) int64 {
	const (
		offset64 uint64 = 1469598103934665603
		prime64  uint64 = 1099511628211
	)
	h := offset64
	for i := 0; i < len(ip); i++ {
		h ^= uint64(ip[i])
		h *= prime64
	}
	return int64(h&0x7fffffffffffffff) + 1
}
