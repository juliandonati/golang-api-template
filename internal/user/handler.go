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
	Response string `json:"response"`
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
	deactivateUser(ctx context.Context, id uint64) error
	reactivateUser(ctx context.Context, id uint64) error
	banUser(ctx context.Context, id uint64) error
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

// GetPublicInfoByID godoc
// @Summary      Devuelve la info pública de un usuario
// @Description  Devuelve la info pública de un usuario (id + nombre)
// @Tags         user
// @Produce      json
// @Param        id   path      int  true  "ID del usuario"
// @Success      200      {object}  UserPublicInfoDTO
// @Failure      400      {object}  errorx.AppError "ID inválido"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno del servidor"
// @Router       /users/{id} [get]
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

// GetMyPublicInfo godoc
// @Summary      Devuelve tu info pública
// @Description  Devuelve la info pública del usuario al que le pertenece el JWT en el Header de Authorization
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Success      200      {object}  UserPublicInfoDTO
// @Failure      400      {object}  errorx.AppError "JWT inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno del servidor"
// @Router       /users/me [get]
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

// GetPrivateInfoByID godoc
// @Summary      Devuelve la info privada de un usuario
// @Description  Devuelve la info privada de un usuario SOLO a los admins (todo menos su contraseña)
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        id   path      int  true  "ID del usuario"
// @Success      200      {object}  UserPrivateInfoDTO
// @Failure      400      {object}  errorx.AppError "JWT inválido o ID inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/details [get]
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

// GetMyPrivateInfo godoc
// @Summary      Devuelve tu info privada
// @Description  Devuelve la info privada del usuario al que le pertenece el JWT en el Header de Authorization
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Success      200      {object}  UserPrivateInfoDTO
// @Failure      400      {object}  errorx.AppError "JWT inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno del servidor"
// @Router       /users/me/details [get]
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

// CreateUser godoc
// @Summary      Crea un usuario
// @Description  Permite SOLO A LOS ADMINS crear un usuario con cualquier rol
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        createUserDTO body      CreateUserDTO  true  "DTO de creación de usuario"
// @Accept       json
// @Success      201      {object}  CreatedUserDTO
// @Failure      400      {object}  errorx.AppError "JWT inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      409      {object}  errorx.AppError "Conflicto por nombre o email"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users [post]
func (h *Handler) CreateUser(c *gin.Context) {
	var createUserDto CreateUserDTO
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

// DeleteUserByID godoc
// @Summary      Elimina un usuario
// @Description  Permite SOLO A LOS ADMINS eliminar un usuario por su ID
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        id path int  true  "ID del usuario a eliminar"
// @Success      204
// @Failure      400      {object}  errorx.AppError "JWT inválido o ID inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id} [delete]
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

// UpdatePasswordByID godoc
// @Summary      Cambiar contraseña de un usuario
// @Description  Permite cambiar la contraseña del usuario al que le pertenece la ID especifica si eres tú, o la de otro usuario si eres admin.
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        updatePasswordDTO body      UpdatePasswordDTO  true  "DTO de actualización de contraseña"
// @Param        id path int true  "ID del usuario a quien se le cambia la contraseña"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Contraseña actualizada con éxito"
// @Failure      400      {object}  errorx.AppError "JWT inválido, ID inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/password [patch]
func (h *Handler) UpdatePasswordByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updatePasswordDto UpdatePasswordDTO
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

// UpdateUsernameByID godoc
// @Summary      Cambiar username de un usuario
// @Description  Permite cambiar el nombre de usuario del usuario al que le pertenece la ID especifica si eres tú, o la de otro usuario si eres admin.
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        updateUsernameDTO body      UpdateUsernameDTO  true  "DTO de actualización de username"
// @Param        id path int true  "ID del usuario a quien se le cambia el nombre de usuario"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Nombre de usuario actualizado con éxito"
// @Failure      400      {object}  errorx.AppError "JWT inválido, ID inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      409      {object}  errorx.AppError "Conflicto por nombre nuevo en uso"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/username [patch]
func (h *Handler) UpdateUsernameByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updateUsernameDto UpdateUsernameDTO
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

// UpdateEmailByID godoc
// @Summary      Cambiar email de un usuario
// @Description  Permite cambiar el correo electrónico del usuario al que le pertenece la ID especifica si eres tú, o la de otro usuario si eres admin.
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        updateEmailDTO body      UpdateEmailDTO  true  "DTO de actualización de email"
// @Param        id path int true  "ID del usuario a quien se le cambia el correo electrónico"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Correo electrónico actualizado con éxito"
// @Failure      400      {object}  errorx.AppError "JWT inválido, ID inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      409      {object}  errorx.AppError "Conflicto por correo electrónico nuevo en uso"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/email [patch]
func (h *Handler) UpdateEmailByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updateEmailDto UpdateEmailDTO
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

// UpdateRoleByID godoc
// @Summary      Cambiar rol de un usuario
// @Description  Permite cambiar el rol del usuario al que le pertenece la ID especifica si eres admin.
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        updateRoleDTO body      UpdateRoleDTO  true  "DTO de actualización de rol"
// @Param        id path int true  "ID del usuario a quien se le cambia el rol"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Rol del usuario actualizado con éxito"
// @Failure      400      {object}  errorx.AppError "JWT inválido, ID inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/role [patch]
func (h *Handler) UpdateRoleByID(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}
	var updateRoleDto UpdateRoleDTO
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

// UpdateMyPassword godoc
// @Summary      Cambiar tu contraseña
// @Description  Permite cambiar la contraseña del usuario logueado actualmente
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        updatePasswordDTO body      UpdatePasswordDTO  true  "DTO de actualización de contraseña"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Contraseña actualizada con éxito"
// @Failure      400      {object}  errorx.AppError "JWT inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/me/password [patch]
func (h *Handler) UpdateMyPassword(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	var updatePasswordDto UpdatePasswordDTO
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

// UpdateMyUsername godoc
// @Summary      Cambiar tu username
// @Description  Permite cambiar el nombre de usuario del usuario logueado actualmente
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        updateUsernameDTO body      UpdateUsernameDTO  true  "DTO de actualización de nombre de usuario"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Nombre de usuario actualizado con éxito"
// @Failure      400      {object}  errorx.AppError "JWT inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      409      {object}  errorx.AppError "Conflicto por nombre de usuario nuevo en uso"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/me/username [patch]
func (h *Handler) UpdateMyUsername(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	var updateUsernameDto UpdateUsernameDTO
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

// UpdateMyEmail godoc
// @Summary      Cambiar tu email
// @Description  Permite cambiar el correo electrónico de usuario del usuario logueado actualmente
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        updateEmailDTO body      UpdateEmailDTO  true  "DTO de actualización de email"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Correo electrónico actualizado con éxito"
// @Failure      400      {object}  errorx.AppError "JWT inválido o cuerpo de petición inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      409      {object}  errorx.AppError "Conflicto por correo electrónico nuevo en uso"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/me/email [patch]
func (h *Handler) UpdateMyEmail(c *gin.Context) {
	id, ok := getIDFromAuthClaims(c)
	if !ok {
		return
	}
	var updateEmailDto UpdateEmailDTO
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

// DeactivateUser godoc
// @Summary      Desactivar usuario
// @Description  Permite desactivar un usuario con su ID si se es admin
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        id path      int  true  "ID del usuario a desactivar"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Usuario desactivado con éxito o usuario ya desactivado"
// @Failure      400      {object}  errorx.AppError "JWT inválido o ID inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      409      {object}  errorx.AppError "El usuario está baneado permanentemente"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/deactivate [post]
func (h *Handler) DeactivateUser(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}

	err := h.service.deactivateUser(c, id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{Response: "Usuario desactivado con éxito"})
}

// ReactivateUser godoc
// @Summary      Reactivar usuario
// @Description  Permite reactivar un usuario con su ID si se es admin
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        id path      int  true  "ID del usuario a reactivar"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Usuario reactivado con éxito o usuario ya activo"
// @Failure      400      {object}  errorx.AppError "JWT inválido o ID inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      409      {object}  errorx.AppError "El usuario está baneado permanentemente"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/reactivate [post]
func (h *Handler) ReactivateUser(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}

	err := h.service.reactivateUser(c, id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{Response: "Usuario reactivado con éxito"})
}

// BanUser godoc
// @Summary      Banear usuario
// @Description  Permite banear un usuario con su ID si se es admin
// @Tags         user
// @Produce      json
// @Security BearerAuth
// @Param        id path      int  true  "ID del usuario a banear"
// @Accept       json
// @Success      200      {object} SuccessfulUpdateResponse "Usuario baneado con éxito o usuario ya baneado"
// @Failure      400      {object}  errorx.AppError "JWT inválido o ID inválido"
// @Failure      401      {object}  errorx.AppError "No iniciaste sesión"
// @Failure      403      {object}  errorx.AppError "Permisos insuficientes"
// @Failure      404      {object}  errorx.AppError "Usuario no encontrado"
// @Failure      500      {object}  errorx.AppError "Error interno"
// @Router       /users/{id}/ban [post]
func (h *Handler) BanUser(c *gin.Context) {
	id, ok := getIDFromParams(c)
	if !ok {
		return
	}

	err := h.service.banUser(c, id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, &SuccessfulUpdateResponse{Response: "Usuario baneado con éxito"})
}

// FUNCIONES HELPER
// Devuelve la id + true si tiene exito, si no, devuelve 0 + false.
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
