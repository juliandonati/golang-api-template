package user

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-api-template/internal/securityx/jwtx"
)

// Recibe el grupo de rutas 'api', y settea las rutas del package User en el mismo.
func SetUserRoutes(api *gin.RouterGroup, handler *Handler, jwtKey string) {
	usersApi := api.Group("/users")
	{
		usersApi.GET("/:id", handler.GetPublicInfoByID)

		// Que necesitan saber QUIENES están realizando la petición para aplicarla según quien son
		requiringAuthentication := usersApi.Group("")
		{
			requiringAuthentication.Use(jwtx.AuthenticationHandler(jwtKey))
			requiringAuthentication.GET("/me", handler.GetMyPublicInfo)
			requiringAuthentication.GET("/me/details", handler.GetMyPrivateInfo)
			requiringAuthentication.PATCH("/me/password", handler.UpdateMyPassword)
			requiringAuthentication.PATCH("/me/username", handler.UpdateMyUsername)
			requiringAuthentication.PATCH("/me/email", handler.UpdateMyEmail)

			// Que necesitan chequear que la id de Param sea la misma que la del JWT
			requiringAuthorization := requiringAuthentication.Group("")
			{
				requiringAuthorization.Use(jwtx.GeneralAuthorizationHandler())
				requiringAuthorization.GET("/:id/details", handler.GetPrivateInfoByID)
				requiringAuthorization.PATCH("/:id/password", handler.UpdatePasswordByID)
				requiringAuthorization.PATCH("/:id/username", handler.UpdateUsernameByID)
				requiringAuthorization.PATCH("/:id/email", handler.UpdateEmailByID)
			}
			// Que necesitan que quien interactúa sea administrador
			requiringAdminAuthorization := requiringAuthentication.Group("")
			{
				requiringAdminAuthorization.Use(jwtx.AdminAuthorizationHandler())
				requiringAdminAuthorization.DELETE("/:id", handler.DeleteUserByID)
				requiringAdminAuthorization.PATCH("/:id/role", handler.UpdateRoleByID)
				requiringAdminAuthorization.POST("", handler.CreateUser)
				requiringAdminAuthorization.POST("/:id/deactivate", handler.DeactivateUser)
				requiringAdminAuthorization.POST("/:id/reactivate", handler.ReactivateUser)
				requiringAdminAuthorization.POST("/:id/ban", handler.BanUser)
			}
		}
	}
}
