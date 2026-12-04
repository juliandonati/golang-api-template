package cmd

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/user"
)

func main() {
	// Inicialización e inyección de dependencias
	userRepository := user.NewRepository()
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	router := gin.Default()

	// User Routes
	router.GET("/users/:id", userHandler.GetByID)
}
