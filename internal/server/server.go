package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/configx"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/health"
	"github.com/golang-api-template/internal/securityx/auth"
	"github.com/golang-api-template/internal/securityx/corsx"
	"github.com/golang-api-template/internal/securityx/jwtx"
	"github.com/golang-api-template/internal/user"
	"gorm.io/gorm"
)

func StartRouter(db *gorm.DB, config *configx.Config) {
	// Inicialización e inyección de dependencias
	healthHandler := health.NewHandler()

	userRepository := user.NewRepository(db)
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	authService := auth.NewService(userRepository, config.JWTKey, config.JWTDuration)
	authHandler := auth.NewHandler(authService)

	router := gin.Default()

	router.Use(corsx.CORSHandler(config.CorsAllowedOrigins...))
	router.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "ruta no encontrada"})
	})

	router.Use(errorx.ErrorHandler())
	api := router.Group("/api/v1")
	{
		// Envolver Routers con el Middleware de CORS, y luego errores

		// Health Routes
		healthApi := api.Group("/health")
		{
			healthApi.GET("", healthHandler.Ping)
		}

		// User Routes
		userApi := api.Group("/users")
		{
			protected := userApi.Group("")
			protected.Use(jwtx.AuthenticationHandler(config.JWTKey))
			protected.Use(jwtx.GeneralAuthorizationHandler())
			{
				protected.GET("/:id", userHandler.GetPublicInfoByID)
			}
		}

		authApi := api.Group("/auth")
		{
			authApi.POST("/register", authHandler.RegisterUser)
			authApi.POST("/login", authHandler.Login)
		}
	}

	// Arrancamos el server (La dirección especificada es de donde escucha las peticiones)
	router.Run("127.0.0.1:8080")
}
