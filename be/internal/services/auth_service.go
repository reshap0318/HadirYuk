package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/reshap0318/hadirYuk/internal/dtos"
	"github.com/reshap0318/hadirYuk/internal/helpers"
	"github.com/reshap0318/hadirYuk/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Failed logins are limited per email+address, per email+IPv6 network, and per email over all addresses.
// An address that logged in to the email recently has only the first limit: failures elsewhere do not block the employee.
const (
	loginWindowSecs    = 15 * 60
	loginMaxPerAddress = 5
	loginMaxPerNetwork = 15
	loginMaxPerEmail   = 30
	loginKnownAddrSecs = 30 * 24 * 60 * 60
)

// dummyPasswordHash is compared for an unknown email, so that it takes as long as a wrong password. Its cost is helpers.PasswordCost.
const dummyPasswordHash = "$2a$10$bMD4viYpqLob4DDf4uoJc.1JEoFqqRFjXh0v/g1DYW4YhaUUZ2Je."

// AuthValidateToken validates a JWT token of the given type and its session. It returns helpers.ErrInvalidToken
// if the user has to sign in again; any other error means that the session could not be checked.
func (s *Services) AuthValidateToken(tokenString, tokenType string) (*helpers.JWTClaims, error) {
	claims, err := helpers.ValidateToken(tokenString, tokenType, s.JWKSManager.GetPublicKey())
	if err != nil {
		return nil, helpers.ErrInvalidToken
	}

	active, err := s.repo.UserSession.IsActive(claims.SessionID, claims.UserID)
	if err != nil {
		s.Logger.LogError("AuthValidateToken", "Failed to check session: %v", err)
		return nil, err
	}
	if !active {
		return nil, helpers.ErrInvalidToken
	}

	return claims, nil
}

// AuthLogin authenticates a user and returns tokens. clientAddr is the visitor's address, for the limit on failed logins.
func (s *Services) AuthLogin(ctx context.Context, email, password, clientAddr string) (*dtos.LoginResponse, error) {
	emailKey := strings.ToLower(email)
	addrKey := emailKey + "|" + clientAddr

	type counter struct {
		limiter *helpers.RateLimiter
		key     string
	}
	counters := []counter{{s.loginAddrLimiter, addrKey}}
	if !s.loginKnownAddrs.Used(addrKey) {
		if network := helpers.ClientNetwork(clientAddr); network != "" {
			counters = append(counters, counter{s.loginNetworkLimiter, emailKey + "|" + network})
		}
		counters = append(counters, counter{s.loginEmailLimiter, emailKey})
	}

	// Count before checking the password, otherwise parallel requests all pass.
	for _, c := range counters {
		info := c.limiter.Allow(c.key)
		if !info.Allowed {
			s.Logger.LogWarn("AuthLogin", "Too many failed logins for %s from %s", email, clientAddr)
			minutes := max(1, int(math.Ceil(time.Until(time.Unix(info.Reset, 0)).Minutes())))
			return nil, &helpers.CustomError{
				Message: fmt.Sprintf("Terlalu banyak percobaan login. Coba lagi dalam %d menit.", minutes),
				Status:  http.StatusTooManyRequests,
			}
		}
	}

	response, err := s.login(email, password)
	if err == nil {
		s.loginAddrLimiter.Clear(addrKey)
		s.loginKnownAddrs.Clear(addrKey) // start its window again
		s.loginKnownAddrs.Allow(addrKey)
	}
	if err != helpers.ErrInvalidCredential {
		for _, c := range counters {
			c.limiter.Refund(c.key)
		}
	}
	return response, err
}

// login checks the credentials and starts a session.
func (s *Services) login(email, password string) (*dtos.LoginResponse, error) {
	s.Logger.LogStart("AuthLogin", "User login attempt: %s", email)

	user, err := s.repo.User.FindByEmail(email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.Logger.LogEndWithError("AuthLogin", "Login failed - database error: %v", err)
		return nil, err
	}
	// MySQL also matches accents ("é" = "e"); compared like the limiter key, such a variant gets no attempts of its own.
	if err != nil || strings.ToLower(user.Email) != strings.ToLower(email) {
		s.checkPassword(password, dummyPasswordHash)
		s.Logger.LogStep("AuthLogin", "User not found: %s", email)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - user not found")
		return nil, helpers.ErrInvalidCredential
	}
	s.Logger.LogStep("AuthLogin", "User found: %s", email)

	if !s.checkPassword(password, user.Password) {
		s.Logger.LogStep("AuthLogin", "Invalid password for user: %s", email)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - invalid password")
		return nil, helpers.ErrInvalidCredential
	}
	s.Logger.LogStep("AuthLogin", "Password validated successfully")

	session, err := s.repo.UserSession.Start(user, time.Now().Add(s.cfg.RefreshExp))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.Logger.LogEndWithError("AuthLogin", "Login failed - password changed or user deleted meanwhile")
		return nil, helpers.ErrInvalidCredential
	}
	if err != nil {
		s.Logger.LogEndWithError("AuthLogin", "Login failed - session not saved: %v", err)
		return nil, err
	}

	token, err := s.generateTokenWithClaims(user, session.ID)
	if err != nil {
		s.Logger.LogError("AuthLogin", "Failed to generate token: %v", err)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - token generation error")
		return nil, err
	}
	s.Logger.LogStep("AuthLogin", "Access token generated")

	refreshToken, err := s.generateRefreshTokenWithClaims(user, session.ID)
	if err != nil {
		s.Logger.LogError("AuthLogin", "Failed to generate refresh token: %v", err)
		s.Logger.LogEndWithError("AuthLogin", "Login failed - refresh token generation error")
		return nil, err
	}
	s.Logger.LogStep("AuthLogin", "Refresh token generated")

	// Reload user with roles for response
	userWithRoles, err := s.repo.User.FindByID(s.repo.User.DB, user.ID, "Roles.Permissions")
	if err != nil {
		s.Logger.LogWarn("AuthLogin", "Failed to load user roles: %v", err)
		userWithRoles = user
	}

	// Cache UserDTO to Redis with fallback
	if s.RedisClient.IsCacheAvailable() {
		userDTO := dtos.ToUserDTO(userWithRoles)
		sessionKey := fmt.Sprintf("session:%d", userWithRoles.ID)
		if err := s.RedisClient.SetJSON(sessionKey, userDTO, s.cfg.Expiration); err != nil {
			s.Logger.LogWarn("AuthLogin", "Failed to cache session to Redis: %v", err)
		} else {
			s.Logger.LogStep("AuthLogin", "Session cached to Redis")
		}
	}

	s.Logger.LogEnd("AuthLogin", "Login successful for user: %s", email)
	return &dtos.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         dtos.UserLiteDTO{
			ID:          userWithRoles.ID,
			Email:       userWithRoles.Email,
			Name:        userWithRoles.Name,
			Avatar:      helpers.GetFileURL(userWithRoles.Avatar),
			CreatedAt:   userWithRoles.CreatedAt,
			Roles:       dtos.ToRoleMiniDTOList(userWithRoles.Roles),
			Permissions: collectPermissions(userWithRoles.Roles),
		},
	}, nil
}

// AuthRefreshToken refreshes the access token using a refresh token.
func (s *Services) AuthRefreshToken(ctx context.Context, refreshToken string) (*dtos.LoginResponse, error) {
	s.Logger.LogStart("AuthRefreshToken", "Token refresh attempt")

	claims, err := s.AuthValidateToken(refreshToken, helpers.TokenTypeRefresh)
	if err != nil {
		s.Logger.LogStep("AuthRefreshToken", "Invalid refresh token: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - invalid token")
		return nil, err
	}
	s.Logger.LogStep("AuthRefreshToken", "Refresh token validated")

	user, err := s.repo.User.FindByID(s.repo.User.DB, claims.UserID)
	if err != nil {
		s.Logger.LogStep("AuthRefreshToken", "User not found: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - user not found")
		if err == helpers.ErrNotFound {
			return nil, helpers.ErrInvalidToken
		}
		return nil, err
	}
	s.Logger.LogStep("AuthRefreshToken", "User found: %s", user.Email)

	if _, err := s.repo.UserSession.UpdateMap(nil, &models.UserSession{ID: claims.SessionID}, map[string]interface{}{
		"expires_at": time.Now().Add(s.cfg.RefreshExp),
	}); err != nil {
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - session not extended: %v", err)
		if err == helpers.ErrNotFound {
			return nil, helpers.ErrInvalidToken
		}
		return nil, err
	}

	token, err := s.generateTokenWithClaims(user, claims.SessionID)
	if err != nil {
		s.Logger.LogError("AuthRefreshToken", "Failed to generate token: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - token generation error")
		return nil, err
	}
	s.Logger.LogStep("AuthRefreshToken", "Access token regenerated")

	newRefreshToken, err := s.generateRefreshTokenWithClaims(user, claims.SessionID)
	if err != nil {
		s.Logger.LogError("AuthRefreshToken", "Failed to generate refresh token: %v", err)
		s.Logger.LogEndWithError("AuthRefreshToken", "Token refresh failed - refresh token generation error")
		return nil, err
	}
	s.Logger.LogStep("AuthRefreshToken", "Refresh token regenerated")

	s.Logger.LogEnd("AuthRefreshToken", "Token refreshed successfully for user: %s", user.Email)
	return &dtos.LoginResponse{
		Token:        token,
		RefreshToken: newRefreshToken,
		User:         dtos.UserLiteDTO{
			ID:          user.ID,
			Email:       user.Email,
			Name:        user.Name,
			Avatar:      helpers.GetFileURL(user.Avatar),
			CreatedAt:   user.CreatedAt,
			Roles:       dtos.ToRoleMiniDTOList(user.Roles),
			Permissions: collectPermissions(user.Roles),
		},
	}, nil
}

// AuthLogout ends the session of the token. Other devices stay signed in.
func (s *Services) AuthLogout(ctx context.Context, token, tokenType string) error {
	claims, err := s.AuthValidateToken(token, tokenType)
	if err != nil {
		return err
	}
	if _, err := s.repo.UserSession.Delete(nil, claims.SessionID); err != nil && err != helpers.ErrNotFound {
		s.Logger.LogError("AuthLogout", "Failed to delete session: %v", err)
		return err
	}
	return nil
}

// Helper functions

func (s *Services) checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// getUserRolesAndPermissions fetches role names and permission names for a user
func (s *Services) getUserRolesAndPermissions(userID uint) (roles []string, permissions []string) {
	user, err := s.repo.User.FindByID(s.repo.User.DB, userID, "Roles.Permissions")
	if err != nil {
		return []string{}, []string{}
	}

	roleSet := make(map[string]bool)
	permSet := make(map[string]bool)

	for _, r := range user.Roles {
		roleSet[r.Name] = true
		for _, p := range r.Permissions {
			permSet[p.Name] = true
		}
	}

	for name := range roleSet {
		roles = append(roles, name)
	}
	for name := range permSet {
		permissions = append(permissions, name)
	}

	if roles == nil {
		roles = []string{}
	}
	if permissions == nil {
		permissions = []string{}
	}

	return roles, permissions
}

func (s *Services) generateTokenWithClaims(user *models.User, sessionID uint) (string, error) {
	return helpers.GenerateToken(
		helpers.TokenTypeAccess,
		sessionID,
		user.ID,
		user.Email,
		s.JWKSManager.GetPrivateKey(),
		s.JWKSManager.GetKeyID(),
		helpers.GetEnvInt("JWT_EXPIRATION", 24),
	)
}

func (s *Services) generateRefreshTokenWithClaims(user *models.User, sessionID uint) (string, error) {
	return helpers.GenerateToken(
		helpers.TokenTypeRefresh,
		sessionID,
		user.ID,
		user.Email,
		s.JWKSManager.GetPrivateKey(),
		s.JWKSManager.GetKeyID(),
		helpers.GetEnvInt("JWT_REFRESH_EXPIRATION", 168),
	)
}

func collectPermissions(roles []models.Role) []dtos.PermissionDTO {
	permSet := make(map[uint]bool)
	var perms []dtos.PermissionDTO
	for _, r := range roles {
		for _, p := range r.Permissions {
			if !permSet[p.ID] {
				permSet[p.ID] = true
				perms = append(perms, dtos.ToPermissionDTO(&p))
			}
		}
	}
	return perms
}

// AuthForgetPassword generates a reset token and sends it via email.
func (s *Services) AuthForgetPassword(ctx context.Context, email string) error {
	s.Logger.LogStart("AuthForgetPassword", "Reset password request for: %s", email)

	user, err := s.repo.User.FindByEmail(email)
	if err != nil {
		s.Logger.LogStep("AuthForgetPassword", "User not found: %s", email)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - user not found")
		return helpers.ErrNotFound
	}

	s.Logger.LogStep("AuthForgetPassword", "User found: %s", email)

	frontendURL := helpers.GetEnv("APP_FE_URL", "http://localhost:3000")

	token, err := helpers.GenerateRandomString(32)
	if err != nil {
		s.Logger.LogError("AuthForgetPassword", "Failed to generate token: %v", err)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - token generation error")
		return err
	}

	s.Logger.LogStep("AuthForgetPassword", "Reset token generated")

	hashedToken, err := helpers.HashString(token)
	if err != nil {
		s.Logger.LogError("AuthForgetPassword", "Failed to hash token: %v", err)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - token hashing error")
		return err
	}

	s.Logger.LogStep("AuthForgetPassword", "Token hashed successfully")

	expiresAt := time.Now().Add(1 * time.Hour)

	passwordReset := &models.PasswordReset{
		Email:     user.Email,
		Token:     hashedToken,
		ExpiresAt: expiresAt,
		Used:      false,
	}

	if _, err := s.repo.PasswordReset.Create(nil, passwordReset); err != nil {
		s.Logger.LogError("AuthForgetPassword", "Failed to save reset token: %v", err)
		s.Logger.LogEndWithError("AuthForgetPassword", "Reset password failed - database error")
		return err
	}

	s.Logger.LogStep("AuthForgetPassword", "Reset token saved to database")

	resetURL := frontendURL + "/reset-password?token=" + token

	// Async email sending dengan logger
	go func() {
		if err := s.EmailClient.SendResetPasswordEmail(user.Email, token, resetURL); err != nil {
			s.Logger.LogError("AuthForgetPassword", "Failed to send reset email to %s: %v", user.Email, err)
		} else {
			s.Logger.LogStep("AuthForgetPassword", "Reset email sent successfully to %s", user.Email)
		}
	}()

	s.Logger.LogEnd("AuthForgetPassword", "Reset password request processed successfully")

	return nil
}

// AuthResetPassword validates token and resets user password.
func (s *Services) AuthResetPassword(ctx context.Context, token, newPassword string) error {
	// Hash token to find in database
	hashedToken, err := helpers.HashString(token)
	if err != nil {
		return helpers.ErrTokenInvalid
	}

	_, err = s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		// Find reset record by token (hashed)
		reset, err := s.repo.PasswordReset.FindByToken(hashedToken)
		if err != nil {
			return nil, helpers.ErrTokenInvalid
		}

		// Check if token is expired
		if reset.ExpiresAt.Before(time.Now()) {
			return nil, helpers.ErrTokenExpired
		}

		// Check if token already used
		if reset.Used {
			return nil, helpers.ErrTokenUsed
		}

		// Find user by email
		user, err := s.repo.User.FindByEmail(reset.Email)
		if err != nil {
			return nil, helpers.ErrNotFound
		}

		// Hash new password
		hashedPassword, err := helpers.HashString(newPassword)
		if err != nil {
			return nil, err
		}

		// Update user password using generic UpdateMap
		if _, err := s.repo.User.UpdateMap(tx, &models.User{Email: reset.Email}, map[string]interface{}{"password": hashedPassword}); err != nil {
			return nil, err
		}

		if err := s.repo.UserSession.DeleteByUser(tx, user.ID); err != nil {
			return nil, err
		}

		// Invalidate the token using generic UpdateMap
		if _, err := s.repo.PasswordReset.UpdateMap(tx, &models.PasswordReset{Token: reset.Token}, map[string]interface{}{"used": true}); err != nil {
			return nil, err
		}

		return nil, nil
	})

	return err
}
