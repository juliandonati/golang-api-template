package configx

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ActiveProfile string
	DBDSN         string
	JWTKey        string
	JWTDuration   string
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

	var dsn string
	switch activeProfile {
	case "prod":
		// Cuando settee PROD, agregar su armado de dirección, compuesta por USERNAME, PASSWORD, etc.
		break
	default:
		dsn = os.Getenv("DBDSN")
	}

	return &Config{
		ActiveProfile: activeProfile,
		DBDSN:         dsn,
		JWTKey:        os.Getenv("JWT_KEY"),
		JWTDuration:   os.Getenv("JWT_DURATION"),
	}
}
