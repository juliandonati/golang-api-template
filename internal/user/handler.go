package user

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/validation"
)

// El Handler no tiene interfaz porque no hace falta para el testing. En cambio, el Service y el Repository, si
type Handler struct {
	service Service
}

type Service interface {
	registerUser(ctx context.Context, user *User) error
	getByID(ctx context.Context, id uint64) (*User, error)
	login(ctx context.Context, loginEntity *User) (*TokenDetails, error)
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterUser(c *gin.Context) {
	var registerDto RegisterDto

	if err := c.ShouldBindJSON(&registerDto); err != nil {
		c.JSON(http.StatusBadRequest, validation.FormatValidationErrors(err))
		return
	}

	user := mapRegisterDtoToEntity(&registerDto)

	err := h.service.registerUser(c, user)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, mapEntityToCreatedUserDto(user))
}

func (h *Handler) Login(c *gin.Context) {
	var loginDto LoginDto

	if err := c.ShouldBindJSON(&loginDto); err != nil {
		// TODO ver si los errores de validación se pueden hacer de forma mas limpia, incorporandolos en el ErrorHandler.
		c.JSON(http.StatusBadRequest, validation.FormatValidationErrors(err))
		return
	}

	TokenDetails, err := h.service.login(c, mapLoginDtoToEntity(&loginDto))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": TokenDetails.AccessToken,
		"token_type":   TOKEN_TYPE,
		"expires_in":   TokenDetails.TokenDurationNumber})
}

func (h *Handler) GetPublicInfoByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(errorx.NewAppError(http.StatusBadRequest, "Id inválido"))
		return
	}

	user, err := h.service.getByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapEntityToUserPublicInfoDto(user))
}
