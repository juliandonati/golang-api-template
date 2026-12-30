package server

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/configx"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/health"
	"github.com/golang-api-template/internal/role"
	"github.com/golang-api-template/internal/securityx/auth"
	"github.com/golang-api-template/internal/securityx/corsx"
	"github.com/golang-api-template/internal/securityx/hasher"
	"github.com/golang-api-template/internal/user"
	"gorm.io/gorm"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func StartRouter(db *gorm.DB, config *configx.Config) {
	// Inicialización e inyección de dependencias
	healthHandler := health.NewHandler()

	userRepository := user.NewRepository(db)
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	authService := auth.NewService(userRepository, config.JWTKey, config.JWTDuration)
	authHandler := auth.NewHandler(authService)

	loadDefaultData(userRepository, config)

	// Inicialización y configuración del Router
	router := gin.Default()

	router.Use(corsx.CORSHandler(config.CorsAllowedOrigins...))
	// Si no existe la ruta, devolvemos un error con el mismo formato que el resto
	// Además, al declarar el handler de NoRoute despues del CORSHandler, indicamos que tiene que pasar por el CORSHandler antes. Esto es muy importante.
	router.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "ruta no encontrada"})
	})
	router.Use(errorx.ErrorHandler())

	if config.ActiveProfile == configx.DEV_PROFILE {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	api := router.Group("/api/v1")
	{
		health.SetHealthRoutes(api, healthHandler)
		user.SetUserRoutes(api, userHandler, config.JWTKey)
		auth.SetAuthRoutes(api, authHandler)
	}

	// Arrancamos el server en el puerto 8080 sin importar la ip, para que escuche las peticiones ahí
	router.Run(":8080")
}

type UserRepo interface {
	SaveUser(ctx context.Context, user *user.User) error
	UpdatePassword(ctx context.Context, id uint64, newPassword string) error
	UpdateRole(ctx context.Context, id uint64, newRole string) error
	GetByUsername(ctx context.Context, username string) (*user.User, error)
}

func loadDefaultData(r UserRepo, config *configx.Config) {
	ctx := context.Background()
	hashedAdminPassword, err := hasher.HashPassword(config.AdminPassword)
	if err != nil {
		log.Print("No se pudo hashear la contraseña predeterminada del admin")
		return
	}

	adminUser, _ := r.GetByUsername(ctx, "admin")
	if adminUser != nil {
		log.Print("El usuario 'admin' ya existe. Actualizando su contraseña y rol...")
		r.UpdatePassword(ctx, adminUser.ID, string(hashedAdminPassword))
		r.UpdateRole(ctx, adminUser.ID, role.ROLE_ADMIN)
		log.Print("Usuario 'admin' actualizado correctamente.")
		return
	}

	if err := r.SaveUser(ctx, &user.User{Username: "admin", Email: "admin@example.com", Password: string(hashedAdminPassword), Role: "ROLE_ADMIN"}); err != nil {
		log.Printf("ERROR: No se pudo crear el admin predeterminado. \n%v", err)
	}
	log.Print("Usuario admin creado correctamente.")
}
