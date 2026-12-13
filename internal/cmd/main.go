package main

import (
	"log"

	// GIN
	"github.com/gin-gonic/gin"

	// Dialecto de SQLITE para GORM, y GORM
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	// Package de User
	"github.com/golang-api-template/internal/user"

	"github.com/golang-api-template/internal/errorx"
)

func main() {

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

	router := gin.Default()

	// Envolver Routers con el Middleware
	router.Use(errorx.ErrorHandler())

	// User Routes
	router.GET("/users/:id", userHandler.GetByID)
	router.POST("/users", userHandler.RegisterUser)

	// Arrancamos el server (La dirección especificada es de donde escucha las peticiones)
	router.Run("127.0.0.1:8080")
}
