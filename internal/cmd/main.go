package cmd

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/user"

	_ "modernc.org/sqlite"
)

func main() {
	// Inicializar la Base de Datos (en memoria)
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Inicialización e inyección de dependencias
	userRepository := user.NewRepository()
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	router := gin.Default()

	// User Routes
	router.GET("/users/:id", userHandler.GetByID)
}
