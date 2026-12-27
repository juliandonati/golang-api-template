package health

import "github.com/gin-gonic/gin"

func SetHealthRoutes(api *gin.RouterGroup, healthHandler *Handler) {
	healthApi := api.Group("/health")
	{
		healthApi.GET("", healthHandler.Ping)
	}
}
