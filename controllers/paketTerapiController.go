package controllers

import (
	"katalion-project/models"
	"katalion-project/validation"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PaketTerapiController struct {
	DB *gorm.DB
}

func NewPaketTerapiController(db *gorm.DB) *PaketTerapiController {
	return &PaketTerapiController{
		DB: db,
	}
}

type AuthInputPaketTerapi struct {
	Pertemuan string `binding:"required" json:"pertemuan"`
	Harga int32 `binding:"required" json:"harga"`
}

func (p *PaketTerapiController) GetAllPaketTerapi(ctx *gin.Context) {
	var paketTerapi []models.PaketTerapi

	err := p.DB.Find(&paketTerapi).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data",
		"data": paketTerapi,
	})
}

func (p *PaketTerapiController) CreatePaketTerapi(ctx *gin.Context) {
	var input AuthInputPaketTerapi

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorPaketTerapi(err),
		})
		return
	}

	paketTerapi := models.PaketTerapi{
		Pertemuan : input.Pertemuan,
		Harga : input.Harga,
	}

	if err := p.DB.Create(&paketTerapi).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menambahkan data",
			"errors": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan data paket konsultasi",
		"data": paketTerapi,
	})
}

func (p *PaketTerapiController) UpdatePaketTerapi(ctx *gin.Context) {
	var paketTerapi models.PaketTerapi

	id := ctx.Param("id")

	if err := p.DB.First(&paketTerapi, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Data tidak ditemukan",
			"errors": err.Error(),
		})
		return
	}

	var input AuthInputPaketTerapi

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorPaketTerapi(err),
		})
		return
	}

	if err := p.DB.Model(&paketTerapi).Updates(input).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengubah data paket terapi",
			"errors": err.Error(),
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengubah data paket terapi",
		"data": paketTerapi,
	})
}