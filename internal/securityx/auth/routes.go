package auth

import "github.com/gin-gonic/gin"

func SetAuthRoutes(api *gin.RouterGroup, authHandler *Handler) {
	authApi := api.Group("/auth")
	{
		authApi.POST("/register", authHandler.RegisterUser)
		authApi.POST("/login", authHandler.Login)
	}
}
