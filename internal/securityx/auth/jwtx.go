package auth

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

const TOKEN_TYPE = "Bearer"

type TokenDetails struct {
	AccessToken         string
	TokenDurationNumber int
}

type UserClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func ValidateJWTAndGetClaims(accessToken string, jwtKey []byte) (*UserClaims, error) {
	userClaims := &UserClaims{}
	token, err := jwt.ParseWithClaims(accessToken, userClaims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("El algoritmo de signing del token debe ser HMAC, pero es %s", t.Method.Alg())
		}

		return []byte(jwtKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("El token es inválido: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("El token es inválido")
	}

	return userClaims, nil
}
