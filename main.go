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

	// Uncomment bagian ini untuk migrate tabel
	// err := databases.DB.AutoMigrate(
	// 	&models.WebProfile{},
	// 	&models.Dokumentasi{},
	// )

	// if err != nil {
	// 	log.Fatal("Gagal membuat tabel:", err)
	// }

	// log.Println("Berhasil membuat tabel")

	webProfileController := controllers.NewWebProfileController(databases.DB)
	userController := controllers.NewUserController(databases.DB)

	router := gin.Default()

	api:=router.Group("/api")
	{

		api.GET("/webProfile", webProfileController.GetAllWebProfile)
		api.POST("/webProfile", webProfileController.CreateWebProfile)
		api.PUT("/webProfile/:id", webProfileController.UpdateWebProfile)

		api.POST("/user", userController.CreateUser)
	}

	router.Run(":8080")
}