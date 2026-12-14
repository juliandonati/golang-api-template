package user

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Las variables por valor son obligatorias. Las variables por referencia pueden ser nil.
var (
	ROLE_USER  string = "ROLE_USER"
	ROLE_ADMIN string = "ROLE_ADMIN"
)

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

// Esto lo voy a mover al model/dto.go de auth cuando cree ese paquete
const TOKEN_TYPE = "Bearer"

type TokenDetails struct {
	AccessToken         string
	TokenDurationNumber int
}

type UserClaims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}
