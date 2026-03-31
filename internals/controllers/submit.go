package controllers

import (
	gamingengine "go-lang-task/internals/gamingEngine"
	"go-lang-task/internals/models"

	"github.com/gin-gonic/gin"
)

var Engine = gamingengine.GameEngine{} // global declaration

func SubmitController() gin.HandlerFunc {
	return func(c *gin.Context) {
		// users := utils.GenerateUsers(1000)

		var user models.UserRequestStruct

		// Bind incoming JSON to UserRequestStruct
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(400, gin.H{"error": "invalid request"})
			return
		}

		// Forward to Game Engine
		Engine.ProcessUser(user)

		c.JSON(200, gin.H{"status": "received"})
	}
}
