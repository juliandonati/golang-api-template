package auth

import "github.com/golang-jwt/jwt/v5"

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

// Los Struct Tag escritos son metadatos utilizados para el Model Binding y la detección de errores
type RegisterDto struct {
	Username string `json:"username" binding:"required,min=3,max=15"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
type LoginDto struct {
	Username string
	Password string
}
