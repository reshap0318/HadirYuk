package helpers

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenType(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for _, made := range []string{TokenTypeAccess, TokenTypeRefresh, ""} {
		token, err := GenerateToken(made, 7, 3, "a@example.test", key, "kid", 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, wanted := range []string{TokenTypeAccess, TokenTypeRefresh} {
			claims, err := ValidateToken(token, wanted, &key.PublicKey)
			if (err == nil) != (made == wanted) {
				t.Errorf("%q token used as %q: err=%v", made, wanted, err)
			}
			if err == nil && (claims.SessionID != 7 || claims.UserID != 3) {
				t.Errorf("claims: %+v", claims)
			}
		}
	}

	expired, err := GenerateToken(TokenTypeAccess, 7, 3, "a@example.test", key, "kid", -1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateToken(expired, TokenTypeAccess, &key.PublicKey); err == nil {
		t.Error("expired token accepted")
	}
	forged, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &JWTClaims{UserID: 3, SessionID: 7, TokenType: TokenTypeAccess}).SignedString([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateToken(forged, TokenTypeAccess, &key.PublicKey); err == nil {
		t.Error("HS256 token accepted")
	}
}
