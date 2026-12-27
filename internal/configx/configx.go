package configx

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

var (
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
		log.Fatalf("Un error ocurrió al intentar cargar las variables de entorno:\n%s", err.Error())
	}
	activeProfile := os.Getenv("ACTIVE_PROFILE")
	activeProfileFile := fmt.Sprintf(".env.%s", activeProfile)

	if err := godotenv.Load(activeProfileFile); err != nil {
		log.Fatalf("Un error ocurrió al intentar cargar las variables de entorno de %s:\n%v", activeProfile, err.Error())
	}

	dbUsername, dbPassword, dbName := os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME")
	var dsn string
	switch activeProfile {
	case "prod":
		// Cuando settee PROD, agregar su armado de dirección, compuesta por USERNAME, PASSWORD, etc.
		break
	default:
		dsn = fmt.Sprintf("postgres://%s:%s@localhost:5432/%s?sslmode=disable", dbUsername, dbPassword, dbName)
	}

	return &Config{
		ActiveProfile:      activeProfile,
		DBDSN:              dsn,
		JWTKey:             os.Getenv("JWT_KEY"),
		JWTDuration:        os.Getenv("JWT_DURATION"),
		CorsAllowedOrigins: strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ","),
		AdminPassword:      os.Getenv("ADMIN_PASSWORD"),
	}
}
