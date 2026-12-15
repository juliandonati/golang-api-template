package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	// GIN
	"github.com/gin-gonic/gin"

	// Dialecto de SQLITE para GORM, y GORM
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	// Package de User
	"github.com/golang-api-template/internal/securityx/auth"
	"github.com/golang-api-template/internal/user"

	"github.com/golang-api-template/internal/errorx"
)

func main() {
	// Carga de variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Fatal("Un error ocurrió al intentar cargar las variables de entorno:\n" + err.Error())
	}
	jwtKey := os.Getenv("JWT_KEY")
	jwtDuration := os.Getenv("JWT_DURATION")

	// Inicializar la Base de Datos (en memoria)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// Migramos el Schema (hacemos que coincida con nuestros modelos en Go)
	db.AutoMigrate(&user.User{})

	// Inicialización e inyección de dependencias
	userRepository := user.NewRepository(db)
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	authService := auth.NewService(userRepository, jwtKey, jwtDuration)
	authHandler := auth.NewHandler(authService)

	router := gin.Default()

	api := router.Group("/api/v1")
	{
		// Envolver Routers con el Middleware
		api.Use(errorx.ErrorHandler())

		// User Routes
		api.GET("/users/:id", userHandler.GetPublicInfoByID)

		api.POST("/auth/register", authHandler.RegisterUser)
		api.POST("/auth/login", authHandler.Login)
	}

	// Arrancamos el server (La dirección especificada es de donde escucha las peticiones)
	router.Run("127.0.0.1:8080")
}
