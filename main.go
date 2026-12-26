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
	PaketTerapiController := controllers.NewPaketTerapiController(databases.DB)
	PaketKonsultasiController := controllers.NewPaketKonsultasiController(databases.DB)
	TesController := controllers.NewTesController(databases.DB)
	KonsultasiController := controllers.NewKonsultasiController(databases.DB)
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

		api.GET("/paketTerapi", PaketTerapiController.GetAllPaketTerapi)
		api.POST("/paketTerapi", PaketTerapiController.CreatePaketTerapi)
		api.PUT("/paketTerapi/:id", PaketTerapiController.UpdatePaketTerapi)

		api.GET("/paketKonsultasi", PaketKonsultasiController.GetAllPaketKonsultasi)
		api.POST("/paketKonsultasi", PaketKonsultasiController.CreatePaketKonsultasi)
		api.PUT("/paketKonsultasi/:id", PaketKonsultasiController.UpdatePaketKonsultasi)

		api.GET("/tes", TesController.GetAllTes)
		api.POST("/tes", TesController.CreateTes)
		api.PUT("/tes/:id", TesController.UpdateTes)
		
		api.GET("/konsultasi", KonsultasiController.GetAllKonsultasi)
		api.POST("/konsultasi", KonsultasiController.CreateKonsultasi)
		api.PUT("/konsultasi/:id", KonsultasiController.UpdateKonsultasi)

		api.POST("/user", userController.CreateUser)
	}

	router.Run(":8080")
}