package securityx

import (
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

func Matches(storedPassword string, enteredPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(enteredPassword)) == nil
}
