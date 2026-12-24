package user

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/role"
	"github.com/golang-api-template/internal/securityx/corsx"
	"github.com/golang-api-template/internal/testx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/gorm"
)

var (
	testDSN        string
	testDB         *gorm.DB
	testHandler    *Handler
	testRouter     *gin.Engine
	testRepository Repository // Para subir información usada en tests de READ, UPDATE, DELETE
)

// A diferencia de como hacía en Spring, en GoLang hago tests de integración desde la capa más externa: el handler
func TestMain(m *testing.M) {
	// Iniciamos la DB de testing usando PostgreSQL en Docker
	ctx := context.Background()
	var postgresContainer *postgres.PostgresContainer
	testDSN, testDB, postgresContainer = testx.SetupTestDatabase(ctx)
	// Creamos las tablas de user
	testDB.AutoMigrate(&User{})

	// Iniciamos las capas e inyectamos sus dependencias
	testRepository = NewRepository(testDB)
	testService := NewService(testRepository)
	testHandler = NewHandler(testService)
	testRouter = setupTestRouter(testHandler)

	// Corremos los tests
	m.Run()

	// Cerramos la DB
	if postgresContainer.Terminate(ctx) != nil {
		log.Fatal("No se pudo cerrar el contenedor de la BD")
	}
}

func TestCRUD(t *testing.T) {
	// HACERLO CUANDO TERMINE EL CRUD DE LOS ADMIN
}

func TestGetPublicInfoByIdReturnsOK(t *testing.T) {
	// Arrange
	cleanDB()
	ctx := t.Context()
	for _, user := range GetTestUsers() {
		require.NoError(t, testRepository.SaveUser(ctx, &user))
	}

	// Preparamos la petición simulada
	userId := 1
	expectedUser := GetTestUsers()[userId-1]
	reqTarget := fmt.Sprintf("/api/v1/users/%d", userId)
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)

	// Creamos el grabador de la respuesta
	rec := httptest.NewRecorder()

	// Act
	// Ejecutamos la petición
	testRouter.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()

	var userPublicInfoDto UserPublicInfoDto
	errDecode := jsonDecoder.Decode(&userPublicInfoDto)

	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d, y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)

	assert.Equal(t, expectedUser.Id, userPublicInfoDto.Id, "Se esperaba el id %v, pero se obtuvo %v",
		expectedUser.Id, userPublicInfoDto.Id)
	assert.Equal(t, expectedUser.Username, userPublicInfoDto.Username, "Se esperaba el username %v, pero se obtuvo %v",
		expectedUser.Username, userPublicInfoDto.Username)
}

func TestGetPublicInfoByIdReturnsNotFound(t *testing.T) {
	// Arrange
	cleanDB()
	ctx := t.Context()
	for _, user := range GetTestUsers() {
		require.NoError(t, testRepository.SaveUser(ctx, &user))
	}

	userId := 999
	reqTarget := fmt.Sprintf("/api/v1/users/%d", userId)
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)

	rec := httptest.NewRecorder()

	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	var responseError errorx.AppError
	errDecode := jsonDecoder.Decode(&responseError)

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d, pero se obtuvo %d", http.StatusNotFound, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)

	assert.Equalf(t, http.StatusNotFound, responseError.StatusCode, "Se esperaba el código de estado (del body) %d pero se obtuvo %d", http.StatusNotFound, responseError.StatusCode)
}

func cleanDB() {
	// Al hacer TRUNCATE, tenemos que tambien resetear las identidades de las PK, para que empiece a contar de vuelta desde 1
	testDB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&User{})
}

func setupTestRouter(handler *Handler) *gin.Engine {
	r := gin.Default()
	r.Use(corsx.CORSHandler())
	r.Use(errorx.ErrorHandler())
	r.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "ruta no encontrada"})
	})

	api := r.Group("/api/v1")
	{
		usersApi := api.Group("/users")
		{
			usersApi.GET("/:id", handler.GetPublicInfoByID)
		}
	}

	return r
}

func GetTestUsers() []User {
	baseTime := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

	return []User{
		{
			Id:        1,
			Username:  "admin_master",
			Email:     "admin@miapp.com",
			Password:  "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // hash dummy de bcrypt
			Role:      role.ROLE_ADMIN,
			CreatedAt: baseTime,
			UpdatedAt: baseTime,
		},
		{
			Id:        2,
			Username:  "juan_perez",
			Email:     "juan.perez@example.com",
			Password:  "$2a$10$wT.7V6N3H2Z1Y4X5W6V7U8O9P0Q1R2S3T4U5V6W7X8Y9Z0A1B2C3D",
			Role:      role.ROLE_USER,
			CreatedAt: baseTime.Add(24 * time.Hour),
			UpdatedAt: baseTime.Add(24 * time.Hour),
		},
		{
			Id:        3,
			Username:  "maria_gomez",
			Email:     "maria.gomez@example.com",
			Password:  "$2a$10$aB1cD2eF3gH4iJ5kL6mN7oP8qR9sT0uV1wX2yZ3aB4cD5eF6gH7iJ",
			Role:      role.ROLE_USER,
			CreatedAt: baseTime.Add(48 * time.Hour),
			UpdatedAt: baseTime.Add(72 * time.Hour), // Simula una actualización posterior
		},
	}
}
