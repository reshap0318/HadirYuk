package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/reshap0318/hadirYuk/internal/helpers"
)

// TrustProxies sets the proxies (comma-separated addresses or CIDRs) whose X-Forwarded-For counts.
// Gin trusts everybody until this is called, so call it for an empty list too: that trusts nobody.
func TrustProxies(r *gin.Engine, list string) error {
	var proxies []string
	for _, p := range strings.Split(list, ",") {
		if p = strings.TrimSpace(p); p != "" {
			proxies = append(proxies, p)
		}
	}
	return r.SetTrustedProxies(proxies)
}

// RateLimit returns a rate limiting middleware that applies globally.
// It sets rate limit headers on all responses and returns 429 when limit exceeded.
func RateLimit(limiter *helpers.RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check rate limit
		info := limiter.Allow(helpers.ClientAddr(c))

		// Set rate limit headers on ALL responses
		c.Header("X-RateLimit-Remaining", strconv.Itoa(info.Remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(info.Reset, 10))

		if !info.Allowed {
			// Calculate retry-after in seconds
			retryAfter := int(info.Reset - time.Now().Unix())
			if retryAfter < 0 {
				retryAfter = 0
			}
			c.Header("Retry-After", strconv.Itoa(retryAfter))

			helpers.ErrorResponse(c, http.StatusTooManyRequests,
				fmt.Sprintf("Terlalu banyak permintaan. Coba lagi dalam %d detik.", retryAfter))
			c.Abort()
			return
		}

		c.Next()
	}
}
