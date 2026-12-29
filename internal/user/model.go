package user

import (
	"time"
)

// Las variables por valor son obligatorias. Las variables por referencia pueden ser nil.
type User struct {
	ID       uint64 // No hace falta ponerle field tag para indicar que es indice. Que se llame ID ya lo hace una PK autoincremental
	Username string `gorm:"unique"`
	Email    string `gorm:"unique"`
	Password string `gorm:"not null"`

	State string `gorm:"not null;default:ACTIVE"`

	Role string `gorm:"not null"`

	// Estos dos campos los detecta y llena automaticamente GORM
	CreatedAt time.Time `gorm:"<-create;not null"`
	UpdatedAt time.Time
}
