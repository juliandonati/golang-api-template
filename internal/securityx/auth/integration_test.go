package auth

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/role"
	"github.com/golang-api-template/internal/securityx"
	"github.com/golang-api-template/internal/securityx/corsx"
	"github.com/golang-api-template/internal/securityx/jwtx"
	"github.com/golang-api-template/internal/testx"
	"github.com/golang-api-template/internal/user"
	"github.com/golang-api-template/internal/validation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	testDB         *gorm.DB
	testHandler    *Handler
	testRouter     *gin.Engine
	testRepository UserRepository // Para subir información usada en tests de READ, UPDATE, DELETE
)

var jwtKey, jwtDuration string

func TestMain(m *testing.M) {
	jwtKey = "jwtKeyParaTesting"
	jwtDuration = "600"

	// Iniciamos la DB de testing usando PostgreSQL en Docker
	ctx := context.Background()
	var postgresContainer *postgres.PostgresContainer
	_, testDB, postgresContainer = testx.SetupTestDatabase(ctx)
	// Creamos las tablas de user
	testDB.AutoMigrate(&user.User{})

	// Iniciamos las capas e inyectamos sus dependencias
	testRepository = user.NewRepository(testDB)
	testService := NewService(testRepository, jwtKey, jwtDuration)
	testHandler = NewHandler(testService)
	testRouter = setupTestRouter(testHandler)

	// Agregamos el tag custom para las contraseñas
	validation.RegisterCustomValidationTags()

	// Corremos los tests
	code := m.Run()

	// Cerramos la DB
	if postgresContainer.Terminate(ctx) != nil {
		log.Fatal("No se pudo cerrar el contenedor de la BD")
	}

	os.Exit(code)
}

func TestRegisterUserReturnsCreatedHTTP(t *testing.T) {
	// Arrange
	cleanDB()
	username, email, password := "nuevo_usuario", "nuevo@example.com", "Password123!"
	reqBody := strings.NewReader(`{"username":"nuevo_usuario","email":"nuevo@example.com","password":"Password123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", reqBody)
	rec := httptest.NewRecorder()

	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	var createdUser user.CreatedUserDTO
	errDecode := jsonDecoder.Decode(&createdUser)
	savedUser, err := testRepository.GetByUsername(t.Context(), username)

	// Assert
	require.Equal(t, http.StatusCreated, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusCreated, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	require.NoError(t, err)
	assert.NotZero(t, createdUser.ID)
	assert.Equal(t, username, createdUser.Username)
	assert.Equal(t, email, createdUser.Email)
	assert.Equal(t, "ACTIVE", savedUser.State)
	assert.Equal(t, role.ROLE_USER, createdUser.Role)
	assert.NotZero(t, createdUser.CreatedAt)
	assert.Equal(t, createdUser.ID, savedUser.ID)
	assert.NotEqual(t, password, savedUser.Password)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(savedUser.Password), []byte(password)))
}
func TestRegisterUserReturnsConflictBecauseOfEmailHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	reqBody := strings.NewReader(`{"username":"nuevo_usuario","email":"admin@miapp.com","password":"Password123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", reqBody)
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
	require.Equal(t, http.StatusConflict, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusConflict, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	assert.Equal(t, http.StatusConflict, responseError.StatusCode)
}

func TestRegisterUserReturnsConflictBecauseOfUsernameHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	reqBody := strings.NewReader(`{"username":"admin_master","email":"nuevo@example.com","password":"Password123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", reqBody)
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
	require.Equal(t, http.StatusConflict, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusConflict, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	assert.Equal(t, http.StatusConflict, responseError.StatusCode)
}

func TestRegisterUserReturnsBadRequestBecauseOfPasswordHTTP(t *testing.T) {
	// Arrange
	cleanDB()
	reqBody := strings.NewReader(`{"username":"nuevo_usuario","email":"nuevo@example.com","password":"weak"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", reqBody)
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
	require.Equal(t, http.StatusBadRequest, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusBadRequest, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	assert.Equal(t, http.StatusBadRequest, responseError.StatusCode)
	assert.NotEmpty(t, responseError.Fields)
}

func TestLoginReturnOKHTTP(t *testing.T) {
	// Arrange
	cleanDB()
	testUser := GetTestUsers()[1]
	password := "Password123!"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)
	testUser.Password = string(hashedPassword)
	require.NoError(t, testRepository.SaveUser(t.Context(), &testUser))

	reqBody := strings.NewReader(`{"username":"juan_perez","password":"Password123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", reqBody)
	rec := httptest.NewRecorder()

	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	var tokenResponse securityx.TokenResponseDTO
	errDecode := jsonDecoder.Decode(&tokenResponse)
	claims, errClaims := jwtx.ValidateJWTAndGetClaims(tokenResponse.AccessToken, []byte(jwtKey))

	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	require.NoError(t, errClaims)
	assert.NotEmpty(t, tokenResponse.AccessToken)
	assert.Equal(t, securityx.TOKEN_TYPE, tokenResponse.TokenType)
	assert.Equal(t, 600, tokenResponse.ExpiresIn)
	assert.Equal(t, "2", claims.Subject)
	assert.Equal(t, role.ROLE_USER, claims.Role)
}
func TestLoginReturnUnauthorizedHTTP(t *testing.T) {
	// Arrange
	cleanDB()
	testUser := GetTestUsers()[1]
	password := "Password123!"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)
	testUser.Password = string(hashedPassword)
	require.NoError(t, testRepository.SaveUser(t.Context(), &testUser))

	reqBody := strings.NewReader(`{"username":"juan_perez","password":"WrongPassword123!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", reqBody)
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
	require.Equal(t, http.StatusUnauthorized, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusUnauthorized, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	assert.Equal(t, http.StatusUnauthorized, responseError.StatusCode)
}

func TestLoginReturnsForbiddenWhenAccountIsInactiveOrBannedHTTP(t *testing.T) {
	testCases := []struct {
		name  string
		state string
	}{
		{name: "InactiveAccount", state: "INACTIVE"},
		{name: "BannedAccount", state: "BANNED"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Arrange
			cleanDB()
			testUser := GetTestUsers()[1]
			password := "Password123!"
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			require.NoError(t, err)
			testUser.Password = string(hashedPassword)
			testUser.State = testCase.state
			require.NoError(t, testRepository.SaveUser(t.Context(), &testUser))
			savedUser, err := gorm.G[user.User](testDB).Where("id = ?", testUser.ID).First(t.Context())
			require.NoError(t, err)
			require.Equal(t, testCase.state, savedUser.State, "El estado de la cuenta debía persistirse como %s", testCase.state)

			reqBody := strings.NewReader(`{"username":"juan_perez","password":"Password123!"}`)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", reqBody)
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
			require.Equal(t, http.StatusForbidden, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusForbidden, res.StatusCode)
			require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
			assert.Equal(t, http.StatusForbidden, responseError.StatusCode)
		})
	}
}

func TestLoginReturnsBadRequestHTTP(t *testing.T) {
	// Arrange
	cleanDB()
	reqBody := strings.NewReader(`{"username":"","password":"we"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", reqBody)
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
	require.Equal(t, http.StatusBadRequest, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusBadRequest, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	assert.Equal(t, http.StatusBadRequest, responseError.StatusCode)
	assert.NotEmpty(t, responseError.Fields)
}

func cleanDB() {
	testDB.Exec("TRUNCATE TABLE users RESTART IDENTITY CASCADE")
}
func cleanDBAndLoadTestUsers(t *testing.T) {
	t.Helper()
	cleanDB()
	ctx := t.Context()
	for _, user := range GetTestUsers() {
		require.NoError(t, testRepository.SaveUser(ctx, &user))
	}
}

func setupTestRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(corsx.CORSHandler())
	r.Use(errorx.ErrorHandler())
	r.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "ruta no encontrada"})
	})

	api := r.Group("/api/v1")
	SetAuthRoutes(api, handler)

	return r
}

func GetTestUsers() []user.User {
	baseTime := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

	return []user.User{
		{
			ID:        1,
			Username:  "admin_master",
			Email:     "admin@miapp.com",
			Password:  "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // hash dummy de bcrypt
			Role:      role.ROLE_ADMIN,
			CreatedAt: baseTime,
			UpdatedAt: baseTime,
		},
		{
			ID:        2,
			Username:  "juan_perez",
			Email:     "juan.perez@example.com",
			Password:  "$2a$10$wT.7V6N3H2Z1Y4X5W6V7U8O9P0Q1R2S3T4U5V6W7X8Y9Z0A1B2C3D",
			Role:      role.ROLE_USER,
			CreatedAt: baseTime.Add(24 * time.Hour),
			UpdatedAt: baseTime.Add(24 * time.Hour),
		},
		{
			ID:        3,
			Username:  "maria_gomez",
			Email:     "maria.gomez@example.com",
			Password:  "$2a$10$aB1cD2eF3gH4iJ5kL6mN7oP8qR9sT0uV1wX2yZ3aB4cD5eF6gH7iJ",
			Role:      role.ROLE_USER,
			CreatedAt: baseTime.Add(48 * time.Hour),
			UpdatedAt: baseTime.Add(72 * time.Hour), // Simula una actualización posterior
		},
	}
}
