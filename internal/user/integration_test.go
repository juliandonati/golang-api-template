package user

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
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
	testDSN        string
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
	testDSN, testDB, postgresContainer = testx.SetupTestDatabase(ctx)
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
	m.Run()

	// Cerramos la DB
	if postgresContainer.Terminate(ctx) != nil {
		log.Fatal("No se pudo cerrar el contenedor de la BD")
	}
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
	reqTarget := "/api/v1/users/me"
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
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.Error(t, &resBody)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como respuesta un error de tipo %s, pero se obtuvo %s", http.StatusNotFound, resBody.StatusCode)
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
	assert.Equal(t, UpdatedUsernameMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedPasswordMessage, resBody.Response)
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
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusNotFound, resBody.StatusCode)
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
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusConflict, resBody.StatusCode)
	assert.NotEqual(t, newUsername, savedUser.Username, "El nombre de usuario se ha actualizado en la BD a pesar del conflicto")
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
	assert.Equal(t, UpdatedEmailMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedPasswordMessage, resBody.Response)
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
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusNotFound, resBody.StatusCode)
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
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusConflict, resBody.StatusCode)
	assert.NotEqual(t, newEmail, savedUser.Email, "El correo electrónico se ha actualizado en la BD a pesar del conflicto")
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
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.Error(t, &resBody)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como respuesta un error de tipo %s, pero se obtuvo %s", http.StatusNotFound, resBody.StatusCode)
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
	require.Equal(t, http.StatusNotFound, res.StatusCode, "Se esperaba el código de estado %d y se obtuvo %d", http.StatusOK, res.StatusCode)
	require.Error(t, &resBody)
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como respuesta un error de tipo %s, pero se obtuvo %s", http.StatusNotFound, resBody.StatusCode)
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
	assert.Equal(t, UpdatedUsernameMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedPasswordMessage, resBody.Response)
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
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusNotFound, resBody.StatusCode)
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
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusConflict, resBody.StatusCode)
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
	assert.Equal(t, UpdatedEmailMessage, resBody.Response, "Se esperaba como respuesta %s, pero se obtuvo %s", UpdatedPasswordMessage, resBody.Response)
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
	assert.ErrorIs(t, errorx.NewResourceNotFoundError(""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusNotFound, resBody.StatusCode)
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
	assert.ErrorIs(t, errorx.NewAppError(http.StatusConflict, ""), &resBody, "Se esperaba como error %s, pero se obtuvo %s", http.StatusConflict, resBody.StatusCode)
	assert.NotEqual(t, newEmail, savedUser.Email, "El correo electrónico se ha actualizado en la BD a pesar del conflicto")
}

// testHelpers

func cleanDB() {
	// Al hacer TRUNCATE, tenemos que tambien resetear las identidades de las PK, para que empiece a contar de vuelta desde 1
	testDB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&User{})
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
	r := gin.Default()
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
