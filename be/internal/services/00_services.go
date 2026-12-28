package services

import (
	"fmt"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/reshap0318/hadirYuk/internal/clients/email"
	"github.com/reshap0318/hadirYuk/internal/clients/face"
	clientOpenai "github.com/reshap0318/hadirYuk/internal/clients/openai"
	"github.com/reshap0318/hadirYuk/internal/database"
	"github.com/reshap0318/hadirYuk/internal/helpers"
	"github.com/reshap0318/hadirYuk/internal/repositories"
)

// JWTConfig holds JWT configuration.
type JWTConfig struct {
	Expiration time.Duration
	RefreshExp time.Duration
}

// Services holds all service dependencies.
type Services struct {
	repo         *repositories.Repositories
	RedisClient  *database.RedisCache
	EmailClient  *email.EmailClient
	Logger       *helpers.Logger
	JWKSManager  *JWKSManager
	Access       *helpers.Access
	FaceService  *FaceService
	cfg          *JWTConfig

	// Failed logins per email+address, email+IPv6 network and email (see AuthLogin)
	loginAddrLimiter    *helpers.RateLimiter
	loginNetworkLimiter *helpers.RateLimiter
	loginEmailLimiter   *helpers.RateLimiter
	resetLimiter        *helpers.RateLimiter // reset links per email
	loginKnownAddrs     *helpers.RateLimiter // not a limit: remembers which address logged in to which email

	// AI chat feature (see internal/services/ai_chat_service.go)
	AiChatClient        *clientOpenai.Client
	AiChatStore         *clientOpenai.Store
	AiChatCfg           *AiChatConfig
	AiChatGlobalLimiter *helpers.RateLimiter
	AiChatUserLimiter   *helpers.RateLimiter
	AiReadOnlyDB        *gorm.DB
}

// NewServices creates and initializes all services.
func NewServices(repo *repositories.Repositories, redisClient *database.RedisCache, emailClient *email.EmailClient, logger *helpers.Logger) *Services {
	services := &Services{
		repo:        repo,
		RedisClient: redisClient,
		EmailClient: emailClient,
		Logger:      logger,
		cfg: &JWTConfig{
			Expiration: time.Duration(helpers.GetEnvInt("JWT_EXPIRATION", 24)) * time.Hour,
			RefreshExp: time.Duration(helpers.GetEnvInt("JWT_REFRESH_EXPIRATION", 168)) * time.Hour,
		},
		loginAddrLimiter:    helpers.NewRateLimiter(loginMaxPerAddress, loginWindowSecs),
		loginNetworkLimiter: helpers.NewRateLimiter(loginMaxPerNetwork, loginWindowSecs),
		loginEmailLimiter:   helpers.NewRateLimiter(loginMaxPerEmail, loginWindowSecs),
		resetLimiter:        helpers.NewRateLimiter(resetMaxPerEmail, 60*60),
		// shortcut: forgotten on restart, store the address with the session if employees then still get blocked.
		loginKnownAddrs: helpers.NewRateLimiter(1, loginKnownAddrSecs),
	}

	// Initialize FaceClient and FaceService
	faceClient := face.NewFaceClient()

	// Panic if GoCV models fail to load (only when built with -tags gocv)
	// Stub implementation (without gocv tag) will not panic
	if err := faceClient.InitError(); err != nil {
		panic(fmt.Sprintf("Face recognition initialization failed: %v. Pastikan file model tersedia: haarcascade_frontalface_default.xml, nn4.small2.v1.t7", err))
	}

	// Override threshold from env if set
	if threshold := helpers.GetEnv("FACE_THRESHOLD", ""); threshold != "" {
		if t, err := strconv.ParseFloat(threshold, 64); err == nil {
			faceClient.SetThreshold(t)
		}
	}

	services.FaceService = NewFaceService(faceClient, logger)

	return services
}
