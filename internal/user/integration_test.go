package user

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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
	"github.com/golang-api-template/internal/testx"
	"github.com/golang-api-template/internal/validation"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Var. Tests de Integración
var (
	testDB         *gorm.DB
	testHandler    *Handler
	testRouter     *gin.Engine
	testRepository Repository // Para subir información usada en tests de READ, UPDATE, DELETE
)

const testJWTKey = "testjwtkey123456"
const testJWTDuration = 600

// A diferencia de como hacía en Spring, en GoLang hago tests de integración desde la capa más externa: el handler
func TestMain(m *testing.M) {
	// Iniciamos la DB de testing usando PostgreSQL en Docker
	ctx := context.Background()
	var postgresContainer *postgres.PostgresContainer
	_, testDB, postgresContainer = testx.SetupTestDatabase(ctx)
	// Creamos las tablas de user
	testDB.AutoMigrate(&User{})

	// Iniciamos las capas e inyectamos sus dependencias
	testRepository = NewRepository(testDB)
	testService := NewService(testRepository)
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

// GetPublicInfoByID
func TestGetPublicInfoByIdReturnsOKHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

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

	var userPublicInfoDto UserPublicInfoDTO
	errDecode := jsonDecoder.Decode(&userPublicInfoDto)

	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d, y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)

	assert.Equal(t, expectedUser.ID, userPublicInfoDto.ID, "Se esperaba el id %v, pero se obtuvo %v",
		expectedUser.ID, userPublicInfoDto.ID)
	assert.Equal(t, expectedUser.Username, userPublicInfoDto.Username, "Se esperaba el username %v, pero se obtuvo %v",
		expectedUser.Username, userPublicInfoDto.Username)
}

func TestGetPublicInfoByIdReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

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

// GetMyPublicInfo

func TestGetMyPublicInfoReturnsOKHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

	// Preparamos la petición simulada
	expectedUser := GetTestUsers()[2]
	reqTarget := "/api/v1/users/me"
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)
	setAuthenticationHeader(t, &expectedUser, req)

	// Creamos el grabador de la respuesta
	rec := httptest.NewRecorder()

	// Act
	// Ejecutamos la petición
	testRouter.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()

	var userPublicInfoDto UserPublicInfoDTO
	errDecode := jsonDecoder.Decode(&userPublicInfoDto)

	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d, y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)

	assert.Equal(t, expectedUser.ID, userPublicInfoDto.ID, "Se esperaba el id %v, pero se obtuvo %v",
		expectedUser.ID, userPublicInfoDto.ID)
	assert.Equal(t, expectedUser.Username, userPublicInfoDto.Username, "Se esperaba el username %v, pero se obtuvo %v",
		expectedUser.Username, userPublicInfoDto.Username)
}

func TestGetMyPublicInfoReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

	reqTarget := "/api/v1/users/me"
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)
	setAuthenticationHeader(t, &User{ID: 999, Username: "notExistent_user"}, req)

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

// GetPrivateInfoByID

func TestGetPrivateInfoByIDReturnsPrivateInfoDTOHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

	// Preparamos la petición simulada
	userId := 1
	expectedUser := GetTestUsers()[userId-1]
	reqTarget := fmt.Sprintf("/api/v1/users/%d/details", userId)
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)
	setAuthenticationHeader(t, &expectedUser, req)

	// Creamos el grabador de la respuesta
	rec := httptest.NewRecorder()

	// Act
	// Ejecutamos la petición
	testRouter.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()

	var userPrivateInfoDto UserPrivateInfoDTO
	errDecode := jsonDecoder.Decode(&userPrivateInfoDto)

	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d, y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)

	assert.Equal(t, expectedUser.ID, userPrivateInfoDto.ID, "Se esperaba el id %v, pero se obtuvo %v",
		expectedUser.ID, userPrivateInfoDto.ID)
	assert.Equal(t, expectedUser.Username, userPrivateInfoDto.Username, "Se esperaba el username %v, pero se obtuvo %v",
		expectedUser.Username, userPrivateInfoDto.Username)
	assert.Equal(t, expectedUser.Email, userPrivateInfoDto.Email, "Se esperaba el email %s, pero se obtuvo %s",
		expectedUser.Email, userPrivateInfoDto.Email)
	assert.Equal(t, expectedUser.Role, userPrivateInfoDto.Role, "Se esperaba el rol %s, pero se obtuvo %s",
		expectedUser.Role, userPrivateInfoDto.Role)
}
func TestGetPrivateInfoByIDReturnsNotFoundErrorHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

	// Preparamos la petición simulada
	unexistentUser := &User{ID: 999, Username: "pedropepitoperez"}
	reqTarget := fmt.Sprintf("/api/v1/users/%d/details", 999)
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)
	setAuthenticationHeader(t, unexistentUser, req)

	// Creamos el grabador de la respuesta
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

func TestGetPrivateInfoByIDReturnsForbiddenHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/1/details", nil)
	setAuthenticationHeader(t, &GetTestUsers()[1], req)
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
}

// GetMyPrivateInfo

func TestGetMyPrivateInfoReturnsPrivateInfoDTOHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

	// Preparamos la petición simulada
	expectedUser := GetTestUsers()[1]
	reqTarget := "/api/v1/users/me/details"
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)
	setAuthenticationHeader(t, &expectedUser, req)

	// Creamos el grabador de la respuesta
	rec := httptest.NewRecorder()

	// Act
	// Ejecutamos la petición
	testRouter.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()

	var userPrivateInfoDto UserPrivateInfoDTO
	errDecode := jsonDecoder.Decode(&userPrivateInfoDto)

	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d, y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)

	assert.Equal(t, expectedUser.ID, userPrivateInfoDto.ID, "Se esperaba el id %v, pero se obtuvo %v",
		expectedUser.ID, userPrivateInfoDto.ID)
	assert.Equal(t, expectedUser.Username, userPrivateInfoDto.Username, "Se esperaba el username %v, pero se obtuvo %v",
		expectedUser.Username, userPrivateInfoDto.Username)
	assert.Equal(t, expectedUser.Email, userPrivateInfoDto.Email, "Se esperaba el email %s, pero se obtuvo %s",
		expectedUser.Email, userPrivateInfoDto.Email)
	assert.Equal(t, expectedUser.Role, userPrivateInfoDto.Role, "Se esperaba el rol %s, pero se obtuvo %s",
		expectedUser.Role, userPrivateInfoDto.Role)
}
func TestGetMyPrivateInfoReturnsNotFoundErrorHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)

	// Preparamos la petición simulada
	reqTarget := "/api/v1/users/me/details"
	req := httptest.NewRequest(http.MethodGet, reqTarget, nil)
	setAuthenticationHeader(t, &User{ID: 999, Username: "notExistent_user"}, req)

	// Creamos el grabador de la respuesta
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

// CreateUser
func TestCreateUserReturnsCreatedHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	// sincroniza la secuencia automática del campo users.id con el ID más alto que ya existe en la tabla:
	require.NoError(t, testDB.Exec("SELECT setval(pg_get_serial_sequence('users', 'id'), (SELECT MAX(id) FROM users))").Error)
	username, email, password := "nuevo_usuario", "nuevo@example.com", "Password123!"
	reqBody := strings.NewReader(fmt.Sprintf(`{"username":"%s","email":"%s","password":"%s","role":"%s"}`,
		username, email, password, role.ROLE_USER))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", reqBody)
	setAuthenticationHeader(t, &GetTestUsers()[0], req)
	rec := httptest.NewRecorder()

	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	var createdUser CreatedUserDTO
	errDecode := jsonDecoder.Decode(&createdUser)

	savedUser, err := gorm.G[User](testDB).Where("username = ?", username).First(t.Context())

	// Assert
	require.Equal(t, http.StatusCreated, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusCreated, res.StatusCode)
	require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
	require.NoError(t, err)
	assert.NotZero(t, createdUser.ID)
	assert.Equal(t, username, createdUser.Username)
	assert.Equal(t, email, createdUser.Email)
	assert.Equal(t, role.ROLE_USER, createdUser.Role)
	assert.Equal(t, savedUser.ID, createdUser.ID)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(savedUser.Password), []byte(password)),
		"La contraseña guardada debe ser un hash válido de la contraseña enviada")
}

func TestCreateUserReturnsBadRequestHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{}`))
	setAuthenticationHeader(t, &GetTestUsers()[0], req)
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

func TestCreateUserReturnsUnauthorizedHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{}`))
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

func TestCreateUserReturnsForbiddenHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	reqBody := strings.NewReader(`{"username":"nuevo_usuario","email":"nuevo@example.com","password":"Password123!","role":"ROLE_USER"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", reqBody)
	setAuthenticationHeader(t, &GetTestUsers()[1], req)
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
}

func TestCreateUserReturnsConflictByEmailHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	reqBody := strings.NewReader(`{"username":"nuevo_usuario","email":"admin@miapp.com","password":"Password123!","role":"ROLE_USER"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", reqBody)
	setAuthenticationHeader(t, &GetTestUsers()[0], req)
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

func TestCreateUserReturnsConflictByUsernameHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	reqBody := strings.NewReader(`{"username":"admin_master","email":"nuevo@example.com","password":"Password123!","role":"ROLE_USER"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", reqBody)
	setAuthenticationHeader(t, &GetTestUsers()[0], req)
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

// DeleteUserByID
func TestDeleteUserByIDReturnsNoContentHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	reqTarget := fmt.Sprintf("/api/v1/users/%d", 1)
	req := httptest.NewRequest("DELETE", reqTarget, nil)
	setAuthenticationHeader(t, &User{ID: 3, Role: role.ROLE_ADMIN}, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	// Assert
	require.Equal(t, http.StatusNoContent, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNoContent, res.StatusCode)
	resBody, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Empty(t, resBody, "El cuerpo de la respuesta debería estar vacío pero contiene %s", string(resBody))
	_, err = testRepository.GetByID(t.Context(), 1)
	assert.Error(t, err)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound, "El usuario debería haberse eliminado")
}

func TestDeleteUserByIDReturnsForbiddenHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/1", nil)
	setAuthenticationHeader(t, &GetTestUsers()[1], req)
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
}

func TestDeleteUserByIDReturnsNoContentWhenUserDoesNotExist(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/999", nil)
	setAuthenticationHeader(t, &GetTestUsers()[0], req)
	rec := httptest.NewRecorder()

	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	// Assert
	require.Equal(t, http.StatusNoContent, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNoContent, res.StatusCode)
	resBody, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	assert.Empty(t, resBody, "El cuerpo de la respuesta debería estar vacío pero contiene %s", string(resBody))
}

// UpdatePasswordByID

func TestUpdatePasswordByIDReturnsOkHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newPassword := "NuevaContraseña!2"
	reqTarget := fmt.Sprintf("/api/v1/users/%d/password", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"password":"%s"}`, newPassword))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody SuccessfulUpdateResponse
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	assert.Equal(t, UpdatedPasswordMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedPasswordMessage, resBody.Response)
	assert.NotEqual(t, newPassword, savedUser.Password, "El valor guardado no debe ser el de la contraseña cruda")
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(savedUser.Password), []byte(newPassword)), "El valor guardado debe ser el hash de la contraseña nueva")
}
func TestUpdatePasswordByIDReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 78
	user := &User{ID: uint64(userID)}
	newPassword := "NuevaContraseña!2"
	reqTarget := fmt.Sprintf("/api/v1/users/%d/password", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"password":"%s"}`, newPassword))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNotFound, res.StatusCode)
	require.Error(t, &resBody)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como respuesta un error de tipo %d, pero se obtuvo %d", http.StatusNotFound, resBody.StatusCode)
}

func TestUpdatePasswordByIDReturnsForbiddenHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/1/password",
		strings.NewReader(`{"password":"Password123!"}`))
	setAuthenticationHeader(t, &GetTestUsers()[1], req)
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
}

// UpdateUsernameByID

func TestUpdateUsernameByIDReturnsOkHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newUsername := "pedritoperez"
	reqTarget := fmt.Sprintf("/api/v1/users/%d/username", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"username":"%s"}`, newUsername))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody SuccessfulUpdateResponse
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	assert.Equal(t, UpdatedUsernameMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedUsernameMessage, resBody.Response)
	assert.Equal(t, newUsername, savedUser.Username, "El nombre de usuario no se ha actualizado en la BD")
}
func TestUpdateUsernameByIDReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	var userID uint64 = 999
	user := &User{ID: userID}
	newUsername := "pedritoperez"
	reqTarget := fmt.Sprintf("/api/v1/users/%d/username", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"username":"%s"}`, newUsername))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNotFound, res.StatusCode)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusNotFound, resBody.StatusCode)
}

func TestUpdateUsernameByIDReturnsConflictHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newUsername := GetTestUsers()[2].Username
	reqTarget := fmt.Sprintf("/api/v1/users/%d/username", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"username":"%s"}`, newUsername))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusConflict, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusConflict, res.StatusCode)
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusConflict, resBody.StatusCode)
	assert.NotEqual(t, newUsername, savedUser.Username, "El nombre de usuario se ha actualizado en la BD a pesar del conflicto")
}

func TestUpdateUsernameByIDReturnsForbiddenHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/1/username",
		strings.NewReader(`{"username":"nuevo_usuario"}`))
	setAuthenticationHeader(t, &GetTestUsers()[1], req)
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
}

// UpdateEmailByID

func TestUpdateEmailByIDReturnsOkHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newEmail := "pedritoperez@gmail.com"
	reqTarget := fmt.Sprintf("/api/v1/users/%d/email", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"email":"%s"}`, newEmail))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody SuccessfulUpdateResponse
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	assert.Equal(t, UpdatedEmailMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedEmailMessage, resBody.Response)
	assert.Equal(t, newEmail, savedUser.Email, "El correo electrónico no se ha actualizado en la BD")
}
func TestUpdateEmailByIDReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	var userID uint64 = 999
	user := &User{ID: userID}
	newEmail := "pedritoperez@gmail.com"
	reqTarget := fmt.Sprintf("/api/v1/users/%d/email", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"email":"%s"}`, newEmail))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNotFound, res.StatusCode)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusNotFound, resBody.StatusCode)
}

func TestUpdateEmailByIDReturnsConflictHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newEmail := GetTestUsers()[2].Email
	reqTarget := fmt.Sprintf("/api/v1/users/%d/email", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"email":"%s"}`, newEmail))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusConflict, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusConflict, res.StatusCode)
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusConflict, resBody.StatusCode)
	assert.NotEqual(t, newEmail, savedUser.Email, "El correo electrónico se ha actualizado en la BD a pesar del conflicto")
}

func TestUpdateEmailByIDReturnsForbiddenHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/1/email",
		strings.NewReader(`{"email":"nuevo@example.com"}`))
	setAuthenticationHeader(t, &GetTestUsers()[1], req)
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
}

// UpdateRoleByID

func TestUpdateRoleByIDReturnsOkHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newRole := role.ROLE_USER
	reqTarget := fmt.Sprintf("/api/v1/users/%d/role", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"role":"%s"}`, newRole))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody SuccessfulUpdateResponse
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	assert.Equal(t, UpdatedRoleMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedRoleMessage, resBody.Response)
	assert.Equal(t, newRole, savedUser.Role, "El valor guardado debe ser el del rol nuevo")
}
func TestUpdateRoleByIDReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 78
	user := &User{ID: uint64(userID), Role: role.ROLE_ADMIN}
	newRole := role.ROLE_USER
	reqTarget := fmt.Sprintf("/api/v1/users/%d/role", userID)
	reqBody := strings.NewReader(fmt.Sprintf(`{"role":"%s"}`, newRole))
	req := httptest.NewRequest("PATCH", reqTarget, reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNotFound, res.StatusCode)
	require.Error(t, &resBody)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como respuesta un error de tipo %d, pero se obtuvo %d", http.StatusNotFound, resBody.StatusCode)
}

func TestUpdateRoleByIDReturnsForbiddenHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/1/role",
		strings.NewReader(`{"role":"ROLE_ADMIN"}`))
	setAuthenticationHeader(t, &GetTestUsers()[1], req)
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
}

// UpdateMyPassword

func TestUpdateMyPasswordReturnsOkHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newPassword := "NuevaContraseña!2"
	reqBody := strings.NewReader(fmt.Sprintf(`{"password":"%s"}`, newPassword))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/password", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody SuccessfulUpdateResponse
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	assert.Equal(t, UpdatedPasswordMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedPasswordMessage, resBody.Response)
	assert.NotEqual(t, newPassword, savedUser.Password, "El valor guardado no debe ser el de la contraseña cruda")
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(savedUser.Password), []byte(newPassword)), "El valor guardado debe ser el hash de la contraseña nueva")
}
func TestUpdateMyPasswordReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 78
	user := &User{ID: uint64(userID)}
	newPassword := "NuevaContraseña!2"
	reqBody := strings.NewReader(fmt.Sprintf(`{"password":"%s"}`, newPassword))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/password", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNotFound, res.StatusCode)
	require.Error(t, &resBody)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como respuesta un error de tipo %d, pero se obtuvo %d", http.StatusNotFound, resBody.StatusCode)
}

// UpdateMyUsername

func TestUpdateMyUsernameReturnsOkHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newUsername := "pedritoperez"
	reqBody := strings.NewReader(fmt.Sprintf(`{"username":"%s"}`, newUsername))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/username", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody SuccessfulUpdateResponse
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	assert.Equal(t, UpdatedUsernameMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedUsernameMessage, resBody.Response)
	assert.Equal(t, newUsername, savedUser.Username, "El nombre de usuario no se ha actualizado en la BD")
}
func TestUpdateMyUsernameReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	var userID uint64 = 999
	user := &User{ID: userID}
	newUsername := "pedritoperez"
	reqBody := strings.NewReader(fmt.Sprintf(`{"username":"%s"}`, newUsername))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/username", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNotFound, res.StatusCode)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusNotFound, resBody.StatusCode)
}

func TestUpdateMyUsernameReturnsConflictHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newUsername := GetTestUsers()[2].Username
	reqBody := strings.NewReader(fmt.Sprintf(`{"username":"%s"}`, newUsername))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/username", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusConflict, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusConflict, res.StatusCode)
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusConflict, resBody.StatusCode)
	assert.NotEqual(t, newUsername, savedUser.Username, "El nombre de usuario se ha actualizado en la BD a pesar del conflicto")
}

// UpdateMyEmail

func TestUpdateMyEmailReturnsOkHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newEmail := "pedritoperez@gmail.com"
	reqBody := strings.NewReader(fmt.Sprintf(`{"email":"%s"}`, newEmail))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/email", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody SuccessfulUpdateResponse
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	assert.Equal(t, UpdatedEmailMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedEmailMessage, resBody.Response)
	assert.Equal(t, newEmail, savedUser.Email, "El correo electrónico no se ha actualizado en la BD")
}
func TestUpdateMyEmailReturnsNotFoundHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	var userID uint64 = 999
	user := &User{ID: userID}
	newEmail := "pedritoperez@gmail.com"
	reqBody := strings.NewReader(fmt.Sprintf(`{"email":"%s"}`, newEmail))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/email", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	// Assert
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusNotFound, res.StatusCode)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusNotFound, resBody.StatusCode)
}

func TestUpdateMyEmailReturnsConflictHTTP(t *testing.T) {
	// Arrange
	cleanDBAndLoadTestUsers(t)
	userID := 1
	user := &GetTestUsers()[userID-1]
	newEmail := GetTestUsers()[2].Email
	reqBody := strings.NewReader(fmt.Sprintf(`{"email":"%s"}`, newEmail))
	req := httptest.NewRequest("PATCH", "/api/v1/users/me/email", reqBody)
	setAuthenticationHeader(t, user, req)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	var resBody errorx.AppError
	jsonDecoder := json.NewDecoder(res.Body)
	jsonDecoder.DisallowUnknownFields()
	require.NoError(t, jsonDecoder.Decode(&resBody))

	savedUser, err := gorm.G[User](testDB).Where("id = ?", userID).First(t.Context())
	require.NoError(t, err)
	// Assert
	require.Equal(t, http.StatusConflict, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusConflict, res.StatusCode)
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %d, pero se obtuvo %d", http.StatusConflict, resBody.StatusCode)
	assert.NotEqual(t, newEmail, savedUser.Email, "El correo electrónico se ha actualizado en la BD a pesar del conflicto")
}

func TestPatchRoutesReturnBadRequestHTTP(t *testing.T) {
	testUsers := GetTestUsers()
	testCases := []struct {
		name string
		path string
		body string
		user *User
	}{
		{name: "UpdatePasswordByID", path: "/api/v1/users/1/password", body: `{}`, user: &testUsers[0]},
		{name: "UpdateUsernameByID", path: "/api/v1/users/1/username", body: `{}`, user: &testUsers[0]},
		{name: "UpdateEmailByID", path: "/api/v1/users/1/email", body: `{}`, user: &testUsers[0]},
		{name: "UpdateRoleByID", path: "/api/v1/users/1/role", body: `{"role":"ROLE_GUEST"}`, user: &testUsers[0]},
		{name: "UpdateMyPassword", path: "/api/v1/users/me/password", body: `{}`, user: &testUsers[1]},
		{name: "UpdateMyUsername", path: "/api/v1/users/me/username", body: `{}`, user: &testUsers[1]},
		{name: "UpdateMyEmail", path: "/api/v1/users/me/email", body: `{}`, user: &testUsers[1]},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Arrange
			cleanDBAndLoadTestUsers(t)
			req := httptest.NewRequest(http.MethodPatch, testCase.path, strings.NewReader(testCase.body))
			setAuthenticationHeader(t, testCase.user, req)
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
		})
	}
}

func TestRoutesWithInvalidIDReturnBadRequestHTTP(t *testing.T) {
	admin := &GetTestUsers()[0]
	testCases := []struct {
		name   string
		method string
		path   string
		body   string
		user   *User
	}{
		{name: "GetPublicInfoByID", method: http.MethodGet, path: "/api/v1/users/invalid"},
		{name: "GetPrivateInfoByID", method: http.MethodGet, path: "/api/v1/users/invalid/details", user: admin},
		{name: "DeleteUserByID", method: http.MethodDelete, path: "/api/v1/users/invalid", user: admin},
		{name: "UpdatePasswordByID", method: http.MethodPatch, path: "/api/v1/users/invalid/password", body: `{"password":"Password123!"}`, user: admin},
		{name: "UpdateUsernameByID", method: http.MethodPatch, path: "/api/v1/users/invalid/username", body: `{"username":"nuevo_usuario"}`, user: admin},
		{name: "UpdateEmailByID", method: http.MethodPatch, path: "/api/v1/users/invalid/email", body: `{"email":"nuevo@example.com"}`, user: admin},
		{name: "UpdateRoleByID", method: http.MethodPatch, path: "/api/v1/users/invalid/role", body: `{"role":"ROLE_USER"}`, user: admin},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Arrange
			cleanDBAndLoadTestUsers(t)
			req := httptest.NewRequest(testCase.method, testCase.path, strings.NewReader(testCase.body))
			if testCase.user != nil {
				setAuthenticationHeader(t, testCase.user, req)
			}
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
		})
	}
}

func TestDeactivateReactivateAndBanUserReturnOKHTTP(t *testing.T) {
	testCases := []struct {
		name          string
		path          string
		initialPath   string
		expectedState string
	}{
		{name: "DeactivateUser", path: "/api/v1/users/1/deactivate", expectedState: "INACTIVE"},
		{name: "ReactivateUser", path: "/api/v1/users/1/reactivate", initialPath: "/api/v1/users/1/deactivate", expectedState: "ACTIVE"},
		{name: "BanUser", path: "/api/v1/users/1/ban", expectedState: "BANNED"},
		{name: "BanInactiveUser", initialPath: "/api/v1/users/1/deactivate", path: "/api/v1/users/1/ban", expectedState: "BANNED"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// Arrange
			cleanDBAndLoadTestUsers(t)
			admin := &GetTestUsers()[0]
			if testCase.initialPath != "" {
				initialReq := httptest.NewRequest(http.MethodPost, testCase.initialPath, nil)
				setAuthenticationHeader(t, admin, initialReq)
				initialRec := httptest.NewRecorder()
				testRouter.ServeHTTP(initialRec, initialReq)
				require.Equal(t, http.StatusOK, initialRec.Code)
			}

			// Act
			for attempt := 0; attempt < 2; attempt++ {
				req := httptest.NewRequest(http.MethodPost, testCase.path, nil)
				setAuthenticationHeader(t, admin, req)
				rec := httptest.NewRecorder()
				testRouter.ServeHTTP(rec, req)
				res := rec.Result()

				jsonDecoder := json.NewDecoder(res.Body)
				jsonDecoder.DisallowUnknownFields()
				var response SuccessfulUpdateResponse
				errDecode := jsonDecoder.Decode(&response)
				res.Body.Close()
				savedUser, err := gorm.G[User](testDB).Where("id = ?", 1).First(t.Context())

				// Assert
				require.Equal(t, http.StatusOK, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
				require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
				require.NoError(t, err)
				assert.NotEmpty(t, response.Response)
				assert.Equal(t, testCase.expectedState, savedUser.State, "Se esperaba el estado %s y se obtuvo %s", testCase.expectedState, savedUser.State)
			}
		})
	}
}

func TestDeactivateReactivateAndBanUserReturnDocumentedErrorsHTTP(t *testing.T) {
	endpoints := []struct {
		name               string
		pathSuffix         string
		conflictWhenBanned bool
	}{
		{name: "DeactivateUser", pathSuffix: "/deactivate", conflictWhenBanned: true},
		{name: "ReactivateUser", pathSuffix: "/reactivate", conflictWhenBanned: true},
		{name: "BanUser", pathSuffix: "/ban", conflictWhenBanned: false},
	}
	testCases := []struct {
		name       string
		id         string
		statusCode int
		authUser   *User
	}{
		{name: "InvalidID", id: "invalid", statusCode: http.StatusBadRequest, authUser: &GetTestUsers()[0]},
		{name: "Unauthorized", id: "1", statusCode: http.StatusUnauthorized},
		{name: "Forbidden", id: "1", statusCode: http.StatusForbidden, authUser: &GetTestUsers()[1]},
		{name: "NotFound", id: "999", statusCode: http.StatusNotFound, authUser: &GetTestUsers()[0]},
	}

	for _, endpoint := range endpoints {
		for _, testCase := range testCases {
			t.Run(endpoint.name+"/"+testCase.name, func(t *testing.T) {
				// Arrange
				cleanDBAndLoadTestUsers(t)
				req := httptest.NewRequest(http.MethodPost, "/api/v1/users/"+testCase.id+endpoint.pathSuffix, nil)
				if testCase.authUser != nil {
					setAuthenticationHeader(t, testCase.authUser, req)
				}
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
				require.Equal(t, testCase.statusCode, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", testCase.statusCode, res.StatusCode)
				require.NoErrorf(t, errDecode, "Error al decodificar la respuesta: %v", errDecode)
				assert.Equal(t, testCase.statusCode, responseError.StatusCode)
			})
		}
	}

	for _, endpoint := range endpoints {
		if !endpoint.conflictWhenBanned {
			continue
		}
		t.Run(endpoint.name+"/BannedUser", func(t *testing.T) {
			// Arrange
			cleanDBAndLoadTestUsers(t)
			banReq := httptest.NewRequest(http.MethodPost, "/api/v1/users/1/ban", nil)
			setAuthenticationHeader(t, &GetTestUsers()[0], banReq)
			banRec := httptest.NewRecorder()
			testRouter.ServeHTTP(banRec, banReq)
			require.Equal(t, http.StatusOK, banRec.Code)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/users/1"+endpoint.pathSuffix, nil)
			setAuthenticationHeader(t, &GetTestUsers()[0], req)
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

			savedUser, err := gorm.G[User](testDB).Where("id = ?", 1).First(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "BANNED", savedUser.State, "El estado del usuario debía seguir siendo BANNED")
		})
	}
}

// testHelpers

func cleanDB() {
	// Al hacer TRUNCATE, tenemos que tambien resetear las identidades de las PK, para que empiece a contar de vuelta desde 1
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
	SetUserRoutes(api, handler, testJWTKey)

	return r
}
func setAuthenticationHeader(t *testing.T, user *User, req *http.Request) {
	t.Helper()
	unsignedToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		securityx.UserClaims{
			Role: user.Role,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   fmt.Sprintf("%d", user.ID),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(testJWTDuration) * time.Second)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		},
	)

	signedToken, err := unsignedToken.SignedString([]byte(testJWTKey))
	require.NoError(t, err)

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", signedToken))
}

func GetTestUsers() []User {
	baseTime := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

	return []User{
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
