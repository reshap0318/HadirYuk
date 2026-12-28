package services

import (
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/reshap0318/hadirYuk/internal/helpers"
)

// A malformed hash is refused at once, and the response time would tell which emails exist.
func TestDummyPasswordHashTakesAsLongAsARealOne(t *testing.T) {
	if cost, err := bcrypt.Cost([]byte(dummyPasswordHash)); err != nil || cost != helpers.PasswordCost {
		t.Errorf("cost %d, %v", cost, err)
	}
}
