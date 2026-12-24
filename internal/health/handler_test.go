package health

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/securityx/corsx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	testRouter  *gin.Engine
	testHandler *Handler
)

const testAllowedOrigin = "http://127.0.0.1"

func TestMain(m *testing.M) {
	testHandler = NewHandler()
	testRouter = setupTestRouter()

	m.Run()
}

func setupTestRouter() *gin.Engine {
	r := gin.Default()
	r.Use(corsx.CORSHandler(testAllowedOrigin))
	r.Use(errorx.ErrorHandler())
	r.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "ruta no encontrada"})
	})
	api := r.Group("/api/v1")
	{

		health := api.Group("/health")
		{
			health.GET("", testHandler.Ping)
		}
	}

	return r
}
func TestCORSHandlerAllowsAllowedOrigin(t *testing.T) {
	// Arrange
	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	origin := "http://127.0.0.1"
	req.Header.Set("Origin", origin)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	resBodyBytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	resBodyText := string(resBodyBytes)
	expectedBodyText := `{"Response":"Pong"}`
	accessControlAllowOrigin := res.Header.Get("Access-Control-Allow-Origin")
	// Assert
	assert.Equal(t, accessControlAllowOrigin, origin, "La respuesta no fue admitida por el CORS cuando debería haberlo sido. Access-Control-Allow-Origin: %s", accessControlAllowOrigin)
	assert.Equal(t, http.StatusOK, res.StatusCode, "La respuesta debería de tener el código de estado %d pero devuelve %d", http.StatusOK, res.StatusCode)
	assert.JSONEq(t, expectedBodyText, resBodyText, "La respuesta debería devolver %s pero devolvió %s", expectedBodyText, resBodyText)
}
func TestCORSHandlerDoesNotAllowUnallowedOrigin(t *testing.T) {
	// Arrange
	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	origin := "http://ejemplo.com"
	req.Header.Set("Origin", origin)
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	resBodyBytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	resBodyText := string(resBodyBytes)
	expectedBodyText := `{"Response":"Pong"}`
	accessControlAllowOrigin := res.Header.Get("Access-Control-Allow-Origin")
	// Assert
	assert.NotEqual(t, accessControlAllowOrigin, origin, "La respuesta fue admitida por el CORS cuando no debía serlo. Access-Control-Allow-Origin: %s", accessControlAllowOrigin)
	assert.Equal(t, http.StatusOK, res.StatusCode, "La respuesta debería de tener el código de estado %d pero devuelve %d", http.StatusOK, res.StatusCode)
	assert.JSONEq(t, expectedBodyText, resBodyText, "La respuesta debería devolver %s pero devolvió %s", expectedBodyText, resBodyText)
}
func TestCORSHandlerAllowOptionsPreflight(t *testing.T) {
	// Arrange
	req := httptest.NewRequest("OPTIONS", "/api/v1/health", nil)
	origin := "http://127.0.0.1"
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	resBodyBytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	resBodyText := string(resBodyBytes)
	expectedBodyText := ``
	accessControlAllowOrigin := res.Header.Get("Access-Control-Allow-Origin")
	// Assert
	assert.Equal(t, accessControlAllowOrigin, origin, "La respuesta no fue admitida por el CORS cuando debería haberlo sido. Access-Control-Allow-Origin: %s", accessControlAllowOrigin)
	assert.Equal(t, http.StatusNoContent, res.StatusCode, "La respuesta debería de tener el código de estado %d pero devuelve %d", http.StatusNoContent, res.StatusCode)
	assert.Equal(t, expectedBodyText, resBodyText, "La respuesta no debería devolver nada pero devolvió %s", resBodyText)
}

func TestCORSHandlerDisallowsOptionsPreflight(t *testing.T) {
	// Arrange
	req := httptest.NewRequest("OPTIONS", "/api/v1/health", nil)
	origin := "http://127.0.0.49"
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	// Act
	testRouter.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	resBodyBytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	resBodyText := string(resBodyBytes)
	expectedBodyText := ``
	accessControlAllowOrigin := res.Header.Get("Access-Control-Allow-Origin")
	// Assert
	assert.NotEqual(t, accessControlAllowOrigin, origin, "La respuesta fue admitida por el CORS cuando no debía serlo. Access-Control-Allow-Origin: %s", accessControlAllowOrigin)
	assert.Equal(t, http.StatusNoContent, res.StatusCode, "La respuesta debería de tener el código de estado %d pero devuelve %d", http.StatusNoContent, res.StatusCode)
	assert.Equal(t, expectedBodyText, resBodyText, "La respuesta no debería devolver nada pero devolvió %s", resBodyText)
}
