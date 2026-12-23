package jwtx

import (
	"log"
	"net/http"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/securityx"
	"github.com/golang-jwt/jwt/v5"
)

func ValidateJWTAndGetClaims(accessToken string, jwtKey []byte) (*securityx.UserClaims, error) {
	userClaims := &securityx.UserClaims{}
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
