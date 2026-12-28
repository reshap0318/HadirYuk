package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/reshap0318/hadirYuk/internal/handlers"
)

// RegisterSystemRoutes registers system-level public routes (health, jwks).
func RegisterSystemRoutes(r *gin.Engine, handlers *handlers.Handlers) {
	r.GET("/health", handlers.HealthCheck)
	r.GET("/.well-known/jwks.json", handlers.JWKSGetKeys)
}

// RegisterStorageRoutes serves storage/public only, through signed links: storage/private holds the JWT private key and the logs.
func RegisterStorageRoutes(r *gin.Engine) {
	r.GET("/storage/public/*file", handlers.StorageFile)
	r.HEAD("/storage/public/*file", handlers.StorageFile)
}

// RegisterSystemProtectedRoutes registers system-level protected routes.
func RegisterSystemProtectedRoutes(r *gin.RouterGroup, handlers *handlers.Handlers) {
	r.POST("/upload", handlers.FileUpload)
}
