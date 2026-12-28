package jwtx

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/role"
	"github.com/golang-api-template/internal/securityx"
)

const ContextAuthClaimsKey = "auth_claims"

func AuthenticationHandler(jwtKey string) gin.HandlerFunc {
	jwtKeyInBytes := []byte(jwtKey)
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			c.Error(errorx.NewAppError(http.StatusUnauthorized, "Debes iniciar sesión para acceder a esta ruta"))
			c.Abort()
			return
		}

		scheme, token, found := strings.Cut(authHeader, " ")
		if !found || !strings.EqualFold(scheme, "Bearer") {
			c.Error(errorx.NewAppError(http.StatusBadRequest, "Debes usar un JWT de tipo Bearer para acceder a esta ruta"))
			c.Abort()
			return
		}

		userClaims, err := ValidateJWTAndGetClaims(token, jwtKeyInBytes)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		c.Set(ContextAuthClaimsKey, userClaims)

		c.Next()
	}
}

// Solo pasa si es admin o si es el usuario sobre quien se aplica la acción
func GeneralAuthorizationHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		authClaims, ok := getAuthClaims(c)
		if !ok {
			c.Error(errorx.InternalError)
			c.Abort()
			return
		}

		if authClaims.Subject != c.Param("id") && authClaims.Role != role.ROLE_ADMIN {
			c.Error(errorx.NewAppError(http.StatusForbidden, "No tienes acceso a esta ruta"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// Solo pasa si es admin
func AdminAuthorizationHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		authClaims, ok := getAuthClaims(c)
		if !ok {
			c.Error(errorx.InternalError)
			c.Abort()
			return
		}

		if authClaims.Role != role.ROLE_ADMIN {
			c.Error(errorx.NewAppError(http.StatusForbidden, "No tienes acceso a esta ruta"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// Función helper para no repetir código
func getAuthClaims(c *gin.Context) (*securityx.UserClaims, bool) {
	rawAuthClaims, exists := c.Get(ContextAuthClaimsKey)
	if !exists {
		log.Print("No se pudieron recuperar los authClaims. Asegurate de usar AuthenticationHandler antes")
		return nil, false
	}

	authClaims, ok := rawAuthClaims.(*securityx.UserClaims)
	if !ok {
		log.Print("No se pudieron castear a UserClaims los authClaims")
		return nil, false
	}

	return authClaims, true
}
