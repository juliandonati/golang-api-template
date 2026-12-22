package testx

import (
	"context"
	"log"
	"sync"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
	gormPostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	once              sync.Once
	postgresContainer *postgres.PostgresContainer
	dbConnection      *gorm.DB
	connStr           string
)

func SetupTestDatabase(ctx context.Context) (string, *gorm.DB, *postgres.PostgresContainer) {
	// Inicializamos el container con la BD, su DSN (connStr), y la conexión a la misma UNA SOLA VEZ (parecido a inicializar un Singleton en Java)
	once.Do(
		func() {
			var errPostgresContainer error
			postgresContainer, errPostgresContainer = postgres.Run(ctx,
				"postgres:16-alpine",
				postgres.WithDatabase("testdb"),
				postgres.WithUsername("testuser"),
				postgres.WithPassword("testpassword"),
				postgres.BasicWaitStrategies(),
			)
			if errPostgresContainer != nil {
				log.Fatal("No se pudo iniciar el contenedor de la BD de pruebas")
			}

			var errCS error
			connStr, errCS = postgresContainer.ConnectionString(ctx)
			if errCS != nil {
				log.Fatal("No se pudo obtener el DSN de la BD de pruebas")
			}

			var errGORM error
			dbConnection, errGORM = gorm.Open(gormPostgres.Open(connStr))
			if errGORM != nil {
				log.Fatal("No se pudo abrir la conexión a la BD")
			}
		})

	// Si ya habiamos inicializado los valores, solo los devolvemos. Esto nos permite compartir un container entre varios tests
	return connStr, dbConnection, postgresContainer
}
