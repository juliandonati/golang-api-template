package main

import (
	"log"

	// Dialecto de POSTGRESQL para GORM, y GORM
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/golang-api-template/internal/configx"
	"github.com/golang-api-template/internal/migrate"
	"github.com/golang-api-template/internal/server"
	"github.com/golang-api-template/internal/validation"

	// Package de User

	// Importamos los docs (para Swagger UI)
	_ "github.com/golang-api-template/docs"
)

// @title           Plantilla de API RESTful en GoLang
// @version         1.0
// @description     Esta es una API de ejemplo documentada con Swagger.
// @host            localhost:8080
// @BasePath        /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Ingresá el token con el formato: Bearer {tu_token}
func main() {
	// Carga de variables de entorno
	config := configx.Load()

	// Inicializar la conexión a la Base de Datos
	db, err := gorm.Open(postgres.Open(config.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatal(err.Error())
	}

	// Migramos el Schema con Goose si hay un .sql nuevo y con un nº mayor en migrations
	if err := migrate.Run(db); err != nil {
		log.Fatalf("Error ejecutando migraciones de DB con Goose: \n%v", err)
	}

	// Registramos los tags de validación personalizados para los DTOs
	validation.RegisterCustomValidationTags()

	// Configuramos los endpoints y arrancamos el router
	server.StartRouter(db, config)
}
