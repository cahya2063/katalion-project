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

	router := gin.Default()

	router.GET("/webProfile", webProfileController.GetAllWebProfile)
	router.POST("/webProfile", webProfileController.CreateWebProfile)
	router.PUT("/webProfile/:id", webProfileController.UpdateWebProfile)

	router.Run(":8080")
}