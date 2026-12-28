package helpers

import (
	"net/netip"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// nowFunc allows mocking time.Now() for testing
var nowFunc = time.Now

// Now returns current time (wrapper for testing)
func Now() time.Time {
	return nowFunc()
}

// maxRateLimitBuckets bounds the memory of one limiter to a few MB.
const maxRateLimitBuckets = 20_000

// RateLimitInfo contains rate limit information for response headers
type RateLimitInfo struct {
	Limit     int   // Maximum requests allowed per window
	Remaining int   // Remaining requests in current window
	Reset     int64 // Unix timestamp when the limit resets
	Allowed   bool  // Whether the request is allowed
}

// bucket counts the requests of a single client in its current window
type bucket struct {
	tokens int
	start  time.Time
}

// RateLimiter allows a number of requests per key in a fixed window, in memory
type RateLimiter struct {
	limit  int
	window time.Duration

	mu        sync.Mutex
	buckets   map[string]*bucket
	nextSweep time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(limit, windowSecs int) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  time.Duration(windowSecs) * time.Second,
		buckets: make(map[string]*bucket),
	}
}

// Allow counts a request for the key and returns whether it is allowed
func (rl *RateLimiter) Allow(key string) *RateLimitInfo {
	now := nowFunc()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	b := rl.buckets[key]
	if b == nil {
		rl.makeRoom(now)
	}
	if b == nil || now.Sub(b.start) >= rl.window {
		b = &bucket{tokens: rl.limit, start: now}
		rl.buckets[key] = b
	}

	allowed := b.tokens > 0
	if allowed {
		b.tokens--
	}
	return &RateLimitInfo{
		Limit:     rl.limit,
		Remaining: b.tokens,
		Reset:     b.start.Add(rl.window).Unix(),
		Allowed:   allowed,
	}
}

// Used reports whether a request of the key was counted in its current window
func (rl *RateLimiter) Used(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	b := rl.buckets[key]
	return b != nil && nowFunc().Sub(b.start) < rl.window
}

// Refund takes back one counted request of the key
func (rl *RateLimiter) Refund(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if b := rl.buckets[key]; b != nil && b.tokens < rl.limit {
		b.tokens++
	}
}

// Clear forgets everything counted for the key
func (rl *RateLimiter) Clear(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.buckets, key)
}

// makeRoom drops the finished windows, at most once per window. The caller holds the lock.
func (rl *RateLimiter) makeRoom(now time.Time) {
	if !now.Before(rl.nextSweep) {
		for key, b := range rl.buckets {
			if now.Sub(b.start) >= rl.window {
				delete(rl.buckets, key)
			}
		}
		rl.nextSweep = now.Add(rl.window)
	}
	// shortcut: a full table forgets an arbitrary client, move the counters to Redis if that ever happens for real.
	if len(rl.buckets) >= maxRateLimitBuckets {
		for key := range rl.buckets {
			delete(rl.buckets, key)
			break
		}
	}
}

// ClientAddr identifies the visitor for rate limits. An IPv6 visitor owns at least a /64, so that counts as one address.
func ClientAddr(c *gin.Context) string {
	addr, err := netip.ParseAddr(c.ClientIP())
	if err != nil {
		return c.ClientIP()
	}
	addr = addr.Unmap()
	if addr.Is6() {
		if prefix, err := addr.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return addr.String()
}

// ClientNetwork returns the /48 around an IPv6 result of ClientAddr, or "" for IPv4: one customer can own many /64.
func ClientNetwork(clientAddr string) string {
	prefix, err := netip.ParsePrefix(clientAddr)
	if err != nil {
		return ""
	}
	return netip.PrefixFrom(prefix.Addr(), 48).Masked().String()
}
