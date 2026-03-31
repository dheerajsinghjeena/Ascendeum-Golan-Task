package routes

import (
	"go-lang-task/internals/controllers"

	"github.com/gin-gonic/gin"
)

func SubmitRoutes(router *gin.RouterGroup) {
	router.POST("/submit", controllers.SubmitController())
}
