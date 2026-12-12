package user

import "time"

type User struct {
	Id       uint64
	Username string
	Email    string
	Password string

	// Estos dos campos los detecta y llena automaticamente GORM
	CreatedAt time.Time
	UpdatedAt time.Time
}
