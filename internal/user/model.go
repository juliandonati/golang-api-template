package user

import (
	"time"
)

// Las variables por valor son obligatorias. Las variables por referencia pueden ser nil.
type User struct {
	Id       uint64
	Username string
	Email    string
	Password string

	Role string

	// Estos dos campos los detecta y llena automaticamente GORM
	CreatedAt time.Time
	UpdatedAt time.Time
}
