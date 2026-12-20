package user

import (
	"context"
	"log"
	_ "net/http/httptest"
	"testing"

	"github.com/golang-api-template/internal/testx"
	"gorm.io/gorm"
)

// A diferencia de como hacía en Spring, en GoLang hago tests de integración desde la capa más externa: el handler

var (
	testDSN string
	testDB  *gorm.DB
)

func TestMain(m *testing.M) {
	// Iniciamos la DB de testing usando PostgreSQL en Docker
	ctx := context.Background()
	testDSN, testDB, postgresContainer := testx.SetupTestDatabase(ctx)

	// Corremos los tests
	m.Run()

	// Cerramos la DB
	if postgresContainer.Terminate(ctx) != nil {
		log.Fatal("No se pudo cerrar el contenedor de la BD")
	}
}
func TestGetPublicInfoByIdReturnsOK(t *testing.T) {

}

func TestGetPublicInfoByIdReturnsNotFound(t *testing.T) {

}
