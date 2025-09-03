package routes

import (
	"github.com/TNAHOM/ATS-system2/controllers"
	"github.com/TNAHOM/ATS-system2/middleware"
	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRoutes *gin.RouterGroup) {
	incomingRoutes.Use(middleware.Authenticate())

	incomingRoutes.GET("/", controllers.GetUsers())
	incomingRoutes.GET("/:user_id", controllers.GetUser())
}
