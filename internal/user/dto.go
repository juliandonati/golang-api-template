package user

import "time"

// Los Struct Tag escritos son metadatos utilizados para el Model Binding y la detección de errores
type RegisterDto struct {
	Username string `json:"username" binding:"required,min=3,max=15"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type CreatedUserDto struct {
	Id        uint64
	Username  string
	Email     string
	Role      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserPublicInfoDto struct {
	Id       uint64
	Username string
}

type LoginDto struct {
	Username string
	Password string
}
