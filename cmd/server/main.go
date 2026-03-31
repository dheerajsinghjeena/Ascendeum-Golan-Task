package main

import (
	"go-lang-task/internals/routes"
	"go-lang-task/internals/utils"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api")

	var submitUserData *gin.RouterGroup = api.Group("/submit-process")

	routes.SubmitRoutes(submitUserData)

	go func() {
		time.Sleep(1 * time.Second)
		utils.GenerateUsers(1000, 20)
	}()
	r.Run(":8080")
}
