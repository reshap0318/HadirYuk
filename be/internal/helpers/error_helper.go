package helpers

import "errors"

// FieldError represents an error tied to a specific field.
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string {
	return e.Message
}

// CustomError represents a custom application error with optional HTTP status override.
type CustomError struct {
	Message string
	Status  int
}

func (e *CustomError) Error() string {
	return e.Message
}

// Common application errors.
var (
	ErrNotFound          = errors.New("record not found")
	ErrInvalidToken      = errors.New("invalid token")
	ErrExpiredToken      = errors.New("token expired")
	ErrInvalidCredential = errors.New("Email atau password salah.")
	ErrTokenInvalid      = errors.New("Tautan reset password tidak berlaku lagi. Minta tautan baru.")
	ErrForbidden         = errors.New("forbidden")
)
