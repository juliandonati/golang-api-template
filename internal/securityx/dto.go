package securityx

import "github.com/golang-jwt/jwt/v5"

// Los Struct Tag escritos son metadatos utilizados para el Model Binding y la detección de errores
type RegisterDTO struct {
	Username string `json:"username" binding:"required,min=3,max=15"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,safe_password"`
}
type LoginDTO struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

const TOKEN_TYPE = "Bearer"

type UserClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type TokenDetails struct {
	AccessToken         string
	TokenDurationNumber int
}

type TokenResponseDTO struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}
