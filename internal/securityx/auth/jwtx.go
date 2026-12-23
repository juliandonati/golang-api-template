package auth

import (
	"log"
	"net/http"

	"github.com/golang-api-template/internal/errorx"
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
			log.Printf("El algoritmo de signing del token debe ser HMAC, pero es %s", t.Method.Alg())
			return nil, errorx.InternalError
		}

		return []byte(jwtKey), nil
	})

	if err != nil || !token.Valid {
		log.Print(err)
		return nil, errorx.NewAppError(http.StatusBadRequest, "JWT inválido")
	}

	return userClaims, nil
}
