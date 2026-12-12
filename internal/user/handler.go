package user

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// El Handler no tiene interfaz porque no hace falta para el testing. En cambio, el Service y el Repository, si
type Handler struct {
	service Service
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterUser(c *gin.Context) {
	var registerDto RegisterDto

	if err := c.BindJSON(&registerDto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "petición de registro inválida"})
		return
	}

	// TODO VALIDACIÓN DE CAMPOS

	user := mapRegisterDtoToEntity(&registerDto)

	err := h.service.registerUser(c, user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el usuario no pudo crearse, revisar campos"})
		return
	}

	c.JSON(http.StatusCreated, mapEntityToCreatedUserDto(user))
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	user, err := h.service.getByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
		return
	}

	c.JSON(http.StatusOK, mapEntityToUserPublicInfoDto(user))
}
