package user

import (
	"time"
)

var (
	ROLE_USER  string = "ROLE_USER"
	ROLE_ADMIN string = "ROLE_ADMIN"
)

// Las variables por valor son obligatorias. Las variables por referencia pueden ser nil.
type User struct {
	Id           uint64
	Username     string
	Email        string
	PasswordHash string

	Role string

	// Estos dos campos los detecta y llena automaticamente GORM
	CreatedAt time.Time
	UpdatedAt time.Time
}
