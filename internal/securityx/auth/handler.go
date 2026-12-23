package auth

import (
	"net/http"

	"context"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/securityx"
	"github.com/golang-api-template/internal/user"
	"github.com/golang-api-template/internal/validation"
)

type Service interface {
	registerUser(c context.Context, user *user.User) error
	loginUser(c context.Context, user *user.User) (*securityx.TokenDetails, error)
}

type Handler struct {
	service Service
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterUser(c *gin.Context) {
	var registerDto securityx.RegisterDto

	if err := c.ShouldBindJSON(&registerDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	userToRegister := mapRegisterDtoToEntity(&registerDto)

	err := h.service.registerUser(c, userToRegister)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, user.MapEntityToCreatedUserDto(userToRegister))
}

func (h *Handler) Login(c *gin.Context) {
	var loginDto securityx.LoginDto

	if err := c.ShouldBindJSON(&loginDto); err != nil {
		// TODO ver si los errores de validación se pueden hacer de forma mas limpia, incorporandolos en el ErrorHandler.
		c.Error(validation.GetValidationErrors(err))
		return
	}

	tokenDetails, err := h.service.loginUser(c, mapLoginDtoToEntity(&loginDto))
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": tokenDetails.AccessToken,
		"token_type":   securityx.TOKEN_TYPE,
		"expires_in":   tokenDetails.TokenDurationNumber})
}
