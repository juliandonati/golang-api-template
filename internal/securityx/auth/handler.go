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

// RegisterUser godoc
// @Summary      Registra a un usuario
// @Description  Registra a un usuario con el rol de usuario normal
// @Tags         auth
// @Produce      json
// @Param        registerDTO   body      securityx.RegisterDTO  true  "DTO de registro"
// @Success      201      {object}  user.CreatedUserDTO
// @Failure      409      {object}  errorx.AppError
// @Router       /auth/register [post]
func (h *Handler) RegisterUser(c *gin.Context) {
	var registerDto securityx.RegisterDTO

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

// Login godoc
// @Summary      Inicia sesión de un usuario
// @Description  Inicia la sesión de un usuario y genera un JWT válido
// @Tags         auth
// @Produce      json
// @Param        loginDTO   body      securityx.LoginDTO  true  "DTO de inicio de sesión"
// @Success      200      {object}  securityx.TokenResponseDTO
// @Failure      401      {object}  errorx.AppError "Combinación de credenciales incorrectas"
// @Failure      403      {object}  errorx.AppError "Cuenta desactivada o baneada"
// @Router       /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var loginDto securityx.LoginDTO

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

	c.JSON(http.StatusOK, &securityx.TokenResponseDTO{AccessToken: tokenDetails.AccessToken, TokenType: securityx.TOKEN_TYPE, ExpiresIn: tokenDetails.TokenDurationNumber})
}
