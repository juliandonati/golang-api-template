package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

// Ping godoc
// @Summary      Pinguear servidor
// @Description  Permite pinguear al servidor para evaluar si se encuentra activo, y en cuanto tiempo responde
// @Tags         health
// @Produce      json
// @Success      200      {object} map[string]string "Pong"
// @Router       /health [get]
func (h *Handler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"Response": "Pong"})
}
