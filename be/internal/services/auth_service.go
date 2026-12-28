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

	resetMaxPerEmail = 3 // reset links per hour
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
			return nil, tooManyRequests("Terlalu banyak percobaan login.", info)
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

// AuthForgetPassword emails a reset link if the email is registered.
func (s *Services) AuthForgetPassword(ctx context.Context, email string) error {
	if info := s.resetLimiter.Allow(strings.ToLower(email)); !info.Allowed {
		return tooManyRequests("Terlalu banyak permintaan reset password.", info)
	}
	// In the background: neither the answer nor its duration may tell whether the email is registered.
	go s.sendResetLink(email)
	return nil
}

func (s *Services) sendResetLink(email string) {
	s.Logger.LogStart("AuthForgetPassword", "Reset password request for: %s", email)

	user, err := s.repo.User.FindByEmail(email)
	// Accent variants also match in MySQL; they would get requests of their own from the limiter.
	if err != nil || strings.ToLower(user.Email) != strings.ToLower(email) {
		s.Logger.LogEnd("AuthForgetPassword", "No email sent, no such user (%v)", err)
		return
	}

	token, err := helpers.GenerateRandomString(32)
	if err != nil {
		s.Logger.LogEndWithError("AuthForgetPassword", "Failed to generate token: %v", err)
		return
	}
	if _, err := s.repo.PasswordReset.Create(nil, &models.PasswordReset{
		Email:     user.Email,
		Token:     helpers.HashToken(token),
		ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		s.Logger.LogEndWithError("AuthForgetPassword", "Failed to save reset token: %v", err)
		return
	}

	resetURL := helpers.GetEnv("APP_FE_URL", "http://localhost:3000") + "/reset-password#token=" + token
	if err := s.EmailClient.SendResetPasswordEmail(user.Email, token, resetURL); err != nil {
		s.Logger.LogEndWithError("AuthForgetPassword", "Failed to send reset email to %s: %v", user.Email, err)
		return
	}
	s.Logger.LogEnd("AuthForgetPassword", "Reset email sent to %s", user.Email)
}

// AuthResetPassword sets a new password with the token of a reset link and ends all sessions of the user.
func (s *Services) AuthResetPassword(ctx context.Context, token, newPassword, clientAddr string) error {
	reset, err := s.repo.PasswordReset.FindUsable(helpers.HashToken(token))
	if err != nil {
		return resetError(err)
	}
	user, err := s.repo.User.FindByEmail(reset.Email)
	if err != nil {
		return resetError(err)
	}
	hashedPassword, err := helpers.HashString(newPassword)
	if err != nil {
		return err
	}

	if err := s.repo.TxManager.WithinTransaction(func(tx *gorm.DB) error {
		// The user row first, like every other password change; of two requests the second one fails here.
		if err := s.repo.User.ReplacePassword(tx, user, hashedPassword); err != nil {
			return err
		}
		if err := s.repo.PasswordReset.Use(tx, reset.ID); err != nil {
			return err
		}
		return s.endAccess(tx, user)
	}); err != nil {
		return resetError(err)
	}

	// The owner of the mailbox: the wrong passwords from before must not block the new one.
	addrKey := strings.ToLower(user.Email) + "|" + clientAddr
	s.loginAddrLimiter.Clear(addrKey)
	s.loginKnownAddrs.Allow(addrKey)
	return nil
}

func resetError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return helpers.ErrTokenInvalid
	}
	return err
}

// endAccess ends every session and open reset link of the user, after a password change.
func (s *Services) endAccess(tx *gorm.DB, user *models.User) error {
	if err := s.repo.PasswordReset.InvalidateByEmail(tx, user.Email); err != nil {
		return err
	}
	return s.repo.UserSession.DeleteByUser(tx, user.ID)
}

// tooManyRequests is the 429 answer of a limiter, with the time left.
func tooManyRequests(message string, info *helpers.RateLimitInfo) error {
	minutes := max(1, int(math.Ceil(time.Until(time.Unix(info.Reset, 0)).Minutes())))
	return &helpers.CustomError{
		Message: fmt.Sprintf("%s Coba lagi dalam %d menit.", message, minutes),
		Status:  http.StatusTooManyRequests,
	}
}
