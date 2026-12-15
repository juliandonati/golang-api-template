package securityx

import "github.com/gin-gonic/gin"

func AuthorizationHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var isAuthorized bool

		// Se verifica el JWT, y se compara con los datos necesarios según el método de seguridad de c/endpoint

		if !isAuthorized {

		}

		c.Next()
	}
}
