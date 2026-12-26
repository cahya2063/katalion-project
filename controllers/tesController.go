package controllers

import (
	"katalion-project/models"
	"katalion-project/validation"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TesController struct {
	DB *gorm.DB
}

func NewTesController(db *gorm.DB) *TesController {
	return &TesController{
		DB: db,
	}
}

type AuthInputTes struct {
	JenisTes string `binding:"required" json:"jenisTes"`
	Harga int32 `binding:"required" json:"harga"`
}

func (p *TesController) GetAllTes(ctx *gin.Context) {
	var tes []models.Tes

	err := p.DB.Find(&tes).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data",
		"data": tes,
	})
}

func (p *TesController) CreateTes(ctx *gin.Context) {
	var input AuthInputTes

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorTes(err),
		})
		return
	}

	tes := models.Tes{
		JenisTes : input.JenisTes,
		Harga : input.Harga,
	}

	if err := p.DB.Create(&tes).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menambahkan data",
			"errors": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan data tes",
		"data": tes,
	})
}

func (p *TesController) UpdateTes(ctx *gin.Context) {
	var tes models.Tes

	id := ctx.Param("id")

	if err := p.DB.First(&tes, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Data tidak ditemukan",
			"errors": err.Error(),
		})
		return
	}

	var input AuthInputTes

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorTes(err),
		})
		return
	}

	updateData := map[string]interface{}{
		"jenisTes": input.JenisTes,
		"harga":    input.Harga,
	}

	if err := p.DB.Model(&tes).Updates(updateData).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengubah data paket konsultasi",
			"errors": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengubah data paket konsultasi",
		"data": tes,
	})
}