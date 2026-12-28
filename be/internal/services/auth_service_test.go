package services

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// A malformed hash is refused at once, and the response time would tell which emails exist.
func TestDummyPasswordHashTakesAsLongAsARealOne(t *testing.T) {
	if cost, err := bcrypt.Cost([]byte(dummyPasswordHash)); err != nil || cost != bcrypt.DefaultCost {
		t.Errorf("cost %d, %v", cost, err)
	}
}
