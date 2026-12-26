package controllers

import (
	"katalion-project/models"
	"katalion-project/validation"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PaketKonsultasiController struct {
	DB *gorm.DB
}

func NewPaketKonsultasiController(db *gorm.DB) *PaketKonsultasiController {
	return &PaketKonsultasiController{
		DB: db,
	}
}

type AuthInputPaketKonsultasi struct {
	Kategori string `binding:"required" json:"kategori"`
	Harga int32 `binding:"required" json:"harga"`
}

func (p *PaketKonsultasiController) GetAllPaketKonsultasi(ctx *gin.Context) {
	var paketKonsultasi []models.PaketKonsultasi

	err := p.DB.Find(&paketKonsultasi).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data",
		"data": paketKonsultasi,
	})
}

func (p *PaketKonsultasiController) CreatePaketKonsultasi(ctx *gin.Context) {
	var input AuthInputPaketKonsultasi

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorPaketKonsultasi(err),
		})
		return
	}

	paketKonsultasi := models.PaketKonsultasi{
		Kategori : input.Kategori,
		Harga : input.Harga,
	}

	if err := p.DB.Create(&paketKonsultasi).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menambahkan data",
			"errors": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan data paket konsultasi",
		"data": paketKonsultasi,
	})
}

func (p *PaketKonsultasiController) UpdatePaketKonsultasi(ctx *gin.Context) {
	var paketKonsultasi models.PaketKonsultasi

	id := ctx.Param("id")

	if err := p.DB.First(&paketKonsultasi, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"message": "Data tidak ditemukan",
			"errors": err.Error(),
		})
		return
	}

	var input AuthInputPaketKonsultasi

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorPaketKonsultasi(err),
		})
		return
	}

	if err := p.DB.Model(&paketKonsultasi).Updates(input).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengubah data paket konsultasi",
			"errors": err.Error(),
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengubah data paket konsultasi",
		"data": paketKonsultasi,
	})
}