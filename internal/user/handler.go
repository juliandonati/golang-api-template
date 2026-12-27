package user

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/securityx"
	"github.com/golang-api-template/internal/securityx/jwtx"
	"github.com/golang-api-template/internal/validation"
)

const (
	UpdatedPasswordMessage = "¡Contraseña actualizada con éxito!"
	UpdatedUsernameMessage = "¡Nombre de usuario actualizado con éxito!"
	UpdatedEmailMessage    = "¡Correo electrónico actualizado con éxito!"
	UpdatedRoleMessage     = "¡El rol del usuario ha sido actualizado con éxito!"
)

type SuccessfulUpdateResponse struct {
	Response string
}

// El Handler no tiene interfaz porque no hace falta para el testing. En cambio, el Service y el Repository, si
type Handler struct {
	service Service
}

type Service interface {
	getByID(ctx context.Context, id uint64) (*User, error)
	createUser(ctx context.Context, user *User) error
	deleteUserByID(ctx context.Context, id uint64) error
	updatePassword(ctx context.Context, id uint64, newPassword string) error
	updateUsername(ctx context.Context, id uint64, newUsername string) error
	updateEmail(ctx context.Context, id uint64, newEmail string) error
	updateRole(ctx context.Context, id uint64, newRole string) error
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) GetPublicInfoByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}

	user, err := h.service.getByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapEntityToUserPublicInfoDto(user))
}
func (h *Handler) GetMyPublicInfo(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	user, err := h.service.getByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapEntityToUserPublicInfoDto(user))
}

func (h *Handler) GetPrivateInfoByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}

	user, err := h.service.getByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapEntityToUserPrivateInfoDto(user))
}

func (h *Handler) GetMyPrivateInfo(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	user, err := h.service.getByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapEntityToUserPrivateInfoDto(user))
}

func (h *Handler) CreateUser(c *gin.Context) {
	var createUserDto CreateUserDto
	if err := c.ShouldBindJSON(&createUserDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}
	user := mapCreateUserDtoToEntity(&createUserDto)
	err := h.service.createUser(c, user)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, MapEntityToCreatedUserDto(user))
}

func (h *Handler) DeleteUserByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}

	if err := h.service.deleteUserByID(c, id); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) UpdatePasswordByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updatePasswordDto UpdatePasswordDto
	if err := c.ShouldBindJSON(&updatePasswordDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	if err := h.service.updatePassword(c, id, mapUpdatePasswordDtoToString(&updatePasswordDto)); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{UpdatedPasswordMessage})
}
func (h *Handler) UpdateUsernameByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updateUsernameDto UpdateUsernameDto
	if err := c.ShouldBindJSON(&updateUsernameDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	if err := h.service.updateUsername(c, id, mapUpdateUsernameDtoToString(&updateUsernameDto)); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{UpdatedUsernameMessage})
}
func (h *Handler) UpdateEmailByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updateEmailDto UpdateEmailDto
	if err := c.ShouldBindJSON(&updateEmailDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	if err := h.service.updateEmail(c, id, mapUpdateEmailDtoToString(&updateEmailDto)); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{UpdatedEmailMessage})
}
func (h *Handler) UpdateRoleByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updateRoleDto UpdateRoleDto
	if err := c.ShouldBindJSON(&updateRoleDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	if err := h.service.updateRole(c, id, mapUpdateRoleDtoToString(&updateRoleDto)); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{UpdatedRoleMessage})
}

func (h *Handler) UpdateMyPassword(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	var updatePasswordDto UpdatePasswordDto
	if err := c.ShouldBindJSON(&updatePasswordDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	if err := h.service.updatePassword(c, id, mapUpdatePasswordDtoToString(&updatePasswordDto)); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{UpdatedPasswordMessage})
}
func (h *Handler) UpdateMyUsername(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	var updateUsernameDto UpdateUsernameDto
	if err := c.ShouldBindJSON(&updateUsernameDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	if err := h.service.updateUsername(c, id, mapUpdateUsernameDtoToString(&updateUsernameDto)); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{UpdatedUsernameMessage})
}
func (h *Handler) UpdateMyEmail(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	var updateEmailDto UpdateEmailDto
	if err := c.ShouldBindJSON(&updateEmailDto); err != nil {
		c.Error(validation.GetValidationErrors(err))
		return
	}

	if err := h.service.updateEmail(c, id, mapUpdateEmailDtoToString(&updateEmailDto)); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{UpdatedEmailMessage})
}

// Devuelve la id + true si no tiene exito, si no, devuelve 0 + false.
func getIDFromParams(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.Error(errorx.NewAppError(http.StatusBadRequest, "Id inválido"))
		return 0, false
	}
	return id, true
}
func getIDFromAuthClaims(c *gin.Context) (uint64, bool) {
	authClaimsRaw, exists := c.Get(jwtx.ContextAuthClaimsKey)
	if !exists {
		c.Error(errorx.NewAppError(http.StatusUnauthorized, "Debes iniciar sesión para acceder a esta ruta"))
		return 0, false
	}
	authClaims, ok := authClaimsRaw.(*securityx.UserClaims)
	if !ok {
		c.Error(errorx.InternalError)
		return 0, false
	}
	id, err := strconv.ParseUint(authClaims.Subject, 10, 64)
	if err != nil {
		c.Error(errorx.InternalError)
		return 0, false
	}

	return id, true
}
