package main

import (
	"katalion-project/controllers"
	"katalion-project/databases"
	// "katalion-project/models"
	// "log"

	"github.com/gin-gonic/gin"
)

func main(){
	databases.ConnectDatabase()

	webProfileController := controllers.NewWebProfileController(databases.DB)
	keluhanController := controllers.NewKeluhancontroller(databases.DB)
	userController := controllers.NewUserController(databases.DB)

	router := gin.Default()

	api:=router.Group("/api")
	{

		api.GET("/webProfile", webProfileController.GetAllWebProfile)
		api.POST("/webProfile", webProfileController.CreateWebProfile)
		api.PUT("/webProfile/:id", webProfileController.UpdateWebProfile)

		api.GET("/keluhan", keluhanController.GetAllKeluhan)
		api.POST("/keluhan", keluhanController.CreateKeluhan)
		api.PUT("/keluhan/:id", keluhanController.UpdateKeluhan)

		api.POST("/user", userController.CreateUser)
	}

	router.Run(":8080")
}