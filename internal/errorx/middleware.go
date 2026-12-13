package errorx

import (
	"errors"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	// 1. Se ejecuta una sola vez

	// 2. La función devuelta se ejecuta dentro de cada request.
	return func(c *gin.Context) {
		c.Next() // Procesamos la petición, y seguimos cuando termine

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			var appErr *AppError
			if errors.As(err, &appErr) {
				c.JSON(appErr.StatusCode, appErr)
				return
			}
		}
	}
}

// Si le pasaramos a r.Use() una func (c *gin.Context){}, se cumpliría lo del paso 2 sin problemas.
