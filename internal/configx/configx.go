package configx

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	DEV_PROFILE  = "dev"
	PROD_PROFILE = "prod"
)

type Config struct {
	ActiveProfile string
	DBDSN         string
	JWTKey        string
	JWTDuration   string

	CorsAllowedOrigins []string

	AdminPassword string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("No se encontró el archivo de variables de entorno, supondremos que se está ejecutando la app en un contenedor:\n%s", err.Error())
		} else {
			log.Fatalf("Error ejecutando .env:%s", err.Error())
		}
	}
	activeProfile := os.Getenv("ACTIVE_PROFILE")
	if activeProfile != DEV_PROFILE && activeProfile != PROD_PROFILE {
		log.Fatal("Has especificado incorrectamente el perfil activo. Debe ser 'dev' o 'prod'")
	}
	if activeProfile == "" {
		activeProfile = DEV_PROFILE
	}

	activeProfileFile := fmt.Sprintf(".env.%s", activeProfile)
	if err := godotenv.Load(activeProfileFile); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("No se encontró el archivo de variables de entorno del perfil %s, supondremos que se está ejecutando la app en un contenedor:\n%v", activeProfile, err.Error())
		} else {
			log.Fatalf("Error ejecutando .env.%s:%s", activeProfile, err.Error())
		}
	}

	var dsn string
	switch activeProfile {
	case PROD_PROFILE:
		dsn = os.Getenv("DSN")
		if dsn == "" {
			log.Fatal("No has especificado el DSN de la BD de producción")
		}
	case DEV_PROFILE:
		dbHostIP, dbUsername, dbPassword, dbName := os.Getenv("DB_HOST"), os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME")
		if dbHostIP == "" {
			log.Fatal("No has especificado el hostname de la BD de desarrollo")
		}
		if dbUsername == "" {
			log.Fatal("No has especificado el username de la BD de desarrollo")
		}
		if dbPassword == "" {
			log.Fatal("No has especificado la contraseña de la BD de desarrollo")
		}
		if dbName == "" {
			log.Fatal("No has especificado el nombre de la BD de desarrollo")
		}
		dsn = fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable", dbUsername, dbPassword, dbHostIP, dbName)
	}
	jwtKey := os.Getenv("JWT_KEY")
	if jwtKey == "" {
		log.Fatal("No has especificado la clave de firmado del JWT")
	}
	jwtDuration := os.Getenv("JWT_DURATION")
	if jwtDuration == "" {
		log.Fatal("No has especificado la duración del JWT")
	}
	if strings.ContainsFunc(jwtDuration, func(r rune) bool {
		return r < '0' || r > '9'
	}) {
		log.Fatal("La variable de entorno de la duración del JWT debe ser un número")
	}
	corsAllowedOrigins := strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",")
	if corsAllowedOrigins[0] == "" {
		log.Fatal("No hay ningun origen permitido por el CORS")
	}
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		log.Fatal("No has especificado la contraseña de 'admin'")
	}

	return &Config{
		ActiveProfile:      activeProfile,
		DBDSN:              dsn,
		JWTKey:             jwtKey,
		JWTDuration:        jwtDuration,
		CorsAllowedOrigins: corsAllowedOrigins,
		AdminPassword:      adminPassword,
	}
}
