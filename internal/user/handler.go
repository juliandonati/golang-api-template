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

	// TODO Crear mapper formal, como tiene que ser
	user := &User{Username: registerDto.Username, Email: registerDto.Email, Password: registerDto.Password}

	err := h.service.RegisterUser(c, user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el usuario no pudo crearse, revisar campos"})
		return
	}

	// TODO Crear mapper formal, como tiene que ser
	c.JSON(http.StatusCreated, &CreatedUserDto{Id: user.Id, Username: user.Username, Email: user.Email,
		CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	user, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
		return
	}

	c.JSON(http.StatusOK, user)
}
