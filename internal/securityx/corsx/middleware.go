package corsx

import (
	"github.com/gin-gonic/gin"
	corsGin "github.com/rs/cors/wrapper/gin"
)

func CORSHandler(allowedOrigins ...string) gin.HandlerFunc {
	corsHandlerFunc := corsGin.New(corsGin.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "DELETE", "PUT"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		MaxAge:           3600,
		AllowCredentials: true,
	})

	return corsHandlerFunc
}
