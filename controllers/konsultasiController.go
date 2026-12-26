package controllers

import (
	"katalion-project/models"
	"katalion-project/validation"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type KonsultasiController struct {
	DB *gorm.DB
}

func NewKonsultasiController(db *gorm.DB) *KonsultasiController {
	return &KonsultasiController{
		DB: db,
	}
}

type AuthInputKonsultasi struct {
	NamaOrtu          string `binding:"required" json:"namaOrtu"`
	NamaAnak          string `binding:"required" json:"namaAnak"`
	NamaPanggilanAnak string `binding:"required" json:"namaPanggilanAnak"`
	Agama             string `binding:"required" json:"agama"`
	Tempat            string `binding:"required" json:"tempat"`
	TanggalLahir      time.Time `binding:"required" json:"tanggalLahir"`
	Alamat			  string `binding:"required" json:"alamat"`
	NoHP 			  string `binding:"required" json:"noHP"`
	KeluhanID 		  uint `binding:"required" json:"keluhanID"`
	PaketTerapiID 	  uint `binding:"required" json:"PaketTerapiID"`
	PaketKonsultasiID uint `binding:"required" json:"PaketKonsultasiID"`
	TesID 			  uint `binding:"required" json:"tesID"`
}

func(k *KonsultasiController) GetAllKonsultasi(ctx *gin.Context) {
	var konsultasi []models.Konsultasi

	if err := k.DB.Preload("Keluhan").Preload("PaketKonsultasi").Preload("PaketTerapi").Preload("Tes").Find(&konsultasi).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data",
			"errors": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data",
		"data": konsultasi,
	})
}

func(k *KonsultasiController) CreateKonsultasi(ctx *gin.Context) {
	var input AuthInputKonsultasi

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorKonsultasi(err),
		})
		return
	}

	errorsMap := validation.ValidationForeignKeyKonsultasi(k.DB, input.KeluhanID, input.PaketTerapiID, input.PaketKonsultasiID, input.TesID)

	if len(errorsMap) > 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi foreignkey gagal",
			"errors": errorsMap,
		})
		return
	}

	konsultasi := models.Konsultasi{
		NamaOrtu: input.NamaOrtu,
		NamaAnak: input.NamaAnak,
		NamaPanggilanAnak: input.NamaPanggilanAnak,
		Agama: input.Agama,
		Tempat: input.Tempat,
		TanggalLahir: input.TanggalLahir,
		Alamat: input.Alamat,
		NoHP: input.NoHP,
		KeluhanID: input.KeluhanID,
		PaketTerapiID: input.PaketTerapiID,
		PaketKonsultasiID: input.PaketKonsultasiID,
		TesID: input.TesID,
	}

	if err := k.DB.Create(&konsultasi).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menambahkan data konsultasi",
			"errors": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan data konsultasi",
		"data": konsultasi,
	})
}

func(k *KonsultasiController) UpdateKonsultasi(ctx *gin.Context) {
	var konsultasi models.Konsultasi

	id := ctx.Param("id")

	if err := k.DB.First(&konsultasi, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Data tidak ditemukan",
			"errors": err.Error(),
		})
		return
	}

	var input AuthInputKonsultasi

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorKonsultasi(err),
		})
		return
	}

	errorsMap := validation.ValidationForeignKeyKonsultasi(k.DB, input.KeluhanID, input.PaketTerapiID, input.PaketKonsultasiID, input.TesID)

	if len(errorsMap) > 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi foreignkey gagal",
			"errors": errorsMap,
		})
		return
	}

	updateData := map[string]interface{}{
		"namaOrtu": input.NamaOrtu,
		"namaAnak":    input.NamaAnak,
		"namaPanggilanAnak": input.NamaPanggilanAnak,
		"agama": input.Agama,
		"tempat": input.Tempat,
		"tanggalLahir": input.TanggalLahir,
		"alamat": input.Alamat,
		"noHP": input.NoHP,
		"keluhanID": input.KeluhanID,
		"paketTerapiID": input.PaketTerapiID,
		"paketKonsultasiID": input.PaketKonsultasiID,
		"tesID": input.TesID,
	}

	if err := k.DB.Model(&konsultasi).Updates(updateData).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengubah data konsultasi",
			"errors": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil mengubah data konsultasi",
		"data": konsultasi,
	})
}