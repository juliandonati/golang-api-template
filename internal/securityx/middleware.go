package securityx

import "github.com/gin-gonic/gin"

func AuthorizationHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var isAuthorized bool

		if !isAuthorized {

		}

		c.Next()
	}
}
