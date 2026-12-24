package controllers

import (
	"katalion-project/models"
	"katalion-project/validation"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type KeluhanController struct {
	DB *gorm.DB
}

func NewKeluhancontroller(db *gorm.DB) *KeluhanController {
	return &KeluhanController{
		DB : db,
	}
}

type AuthInputKeluhan struct {
	Nama string `json:"nama" binding:"required"`
	Deskripsi string `json:"deskripsi" binding:"required"`
}

func (k *KeluhanController) GetAllKeluhan(ctx *gin.Context) {
	var keluhans []models.Keluhan

	err := k.DB.Find(&keluhans).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data",
		"data": keluhans,
	})
}

func (k *KeluhanController) CreateKeluhan(ctx *gin.Context) {
	var input AuthInputKeluhan

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors": validation.ValidationErrorKeluhan(err),
		})
		return
	}

	keluhan := models.Keluhan{
        Nama : input.Nama,
        Deskripsi : input.Deskripsi,
    }

	if err := k.DB.Create(&keluhan).Error; err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Gagal menambahkan data",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil menambahkan keluhan",
		"data": keluhan,
	})
}

func (w *KeluhanController) UpdateKeluhan(ctx *gin.Context) {
    var keluhan models.WebProfile

    id := ctx.Param("id")

    // Cek apakah data tersedia
    if err := w.DB.First(&keluhan, id).Error; err != nil {
        ctx.JSON(http.StatusNotFound, gin.H{
            "message": "Keluhan tidak ditemukan",
        })
        return
    }

    // Mengambil data baru dari request body
    var input AuthInputWebProfile

    if err := ctx.ShouldBindJSON(&input); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "success": false,
            "message": "Format data tidak valid",
            "errors":  validation.ValidationErrorKeluhan(err),
        })
        return
    }

    // Update data
    if err := w.DB.Model(&keluhan).Updates(input).Error; err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal memperbarui keluhan",
            "error":   err.Error(),
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "message": "Berhasil memperbarui keluhan",
        "data":    keluhan,
    })
}