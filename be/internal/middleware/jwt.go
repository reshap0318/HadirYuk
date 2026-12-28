package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/reshap0318/hadirYuk/internal/helpers"
	"github.com/reshap0318/hadirYuk/internal/services"
)

// JWTAuth returns a JWT authentication middleware.
func JWTAuth(svcs *services.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			helpers.Unauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		// Check Bearer prefix
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			helpers.Unauthorized(c, "Invalid authorization header format")
			c.Abort()
			return
		}

		token := parts[1]

		// Validate token
		claims, err := svcs.AuthValidateToken(token, helpers.TokenTypeAccess)
		if errors.Is(err, helpers.ErrInvalidToken) {
			helpers.Unauthorized(c, "Sesi Anda sudah berakhir. Silakan login kembali.")
			c.Abort()
			return
		}
		if err != nil {
			// Not a 401: the frontend would sign the user out because the database is away for a moment.
			helpers.InternalServerError(c, "Sesi Anda belum bisa diperiksa. Coba lagi sebentar.")
			c.Abort()
			return
		}

		// Set user info in request context and gin context
		ctx := context.WithValue(c.Request.Context(), helpers.KeyUserID, claims.UserID)
		c.Request = c.Request.WithContext(ctx)

		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("session_id", claims.SessionID)

		c.Next()
	}
}
