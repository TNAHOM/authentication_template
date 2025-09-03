package routes

import (
	"github.com/TNAHOM/ATS-system2/controllers"
	"github.com/gin-gonic/gin"
)

func AuthRoutes(incomingRoutes *gin.RouterGroup) {
	incomingRoutes.POST("signup", controllers.SignUp())
	incomingRoutes.POST("login", controllers.Login())
}
