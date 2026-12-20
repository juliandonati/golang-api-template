package main

import (
	"log"

	// Dialecto de POSTGRESQL para GORM, y GORM
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/golang-api-template/internal/configx"
	"github.com/golang-api-template/internal/server"

	// Package de User

	"github.com/golang-api-template/internal/user"
)

func main() {
	// Carga de variables de entorno
	config := configx.Load()

	// Inicializar la conexión a la Base de Datos
	db, err := gorm.Open(postgres.Open(config.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatal(err.Error())
	}

	// Migramos el Schema solamente en DEV
	if config.ActiveProfile == configx.DEV_PROFILE {
		if errAM := db.AutoMigrate(&user.User{}); err != nil {
			log.Fatalf("No se pudo migrar la BD correctamente: %v", errAM.Error())
		}
	}

	// Configuramos los endpoints y arrancamos el router
	server.StartRouter(db, config)
}
