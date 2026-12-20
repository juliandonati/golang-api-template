package testx

import (
	"context"
	"log"
	"os/user"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
	gormPostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func AssertNil[T any](t *testing.T, fieldName string, received *T) {
	t.Helper()
	if received != nil {
		t.Fatalf("Se esperaba que %s fuera nil y no lo es", fieldName)
	}
}

func AssertNotNil[T any](t *testing.T, fieldName string, received *T) {
	t.Helper()
	if received == nil {
		t.Fatalf("Se esperaba un %s y se obtuvo nil", fieldName)
	}
}

func AssertEquals[T comparable](t *testing.T, fieldName string, expected, received T) {
	t.Helper()
	if expected != received {
		t.Fatalf("%s devuelto no esperado, debía dar %v y dió %v", fieldName, expected, received)
	}
}

func AssertCalls(t *testing.T, funcName string, expected uint, called uint) {
	t.Helper()
	if expected != called {
		t.Fatalf("%s debería haberse llamado %v veces, pero se llamó %v veces", funcName, expected, called)
	}
}

func SetupTestDatabase(ctx context.Context) (string, *gorm.DB, *postgres.PostgresContainer) {
	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpassword"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Fatal("No se pudo iniciar el contenedor de la BD de pruebas")
	}

	connStr, errCS := postgresContainer.ConnectionString(ctx)
	if errCS != nil {
		log.Fatal("No se pudo obtener el DSN de la BD de pruebas")
	}
	db, err := gorm.Open(gormPostgres.Open(connStr))

	db.AutoMigrate(&user.User{})
	return connStr, db, postgresContainer
}
