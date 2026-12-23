package controllers

import (
	"katalion-project/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WebProfileController struct {
    DB *gorm.DB
}

func NewWebProfileController(db *gorm.DB) *WebProfileController {
    return &WebProfileController{
        DB: db,
    }
}

func (w *WebProfileController) GetAllWebProfile(ctx *gin.Context) {
    var webProfiles []models.WebProfile

    err := w.DB.Preload("Dokumentasi").Find(&webProfiles).Error

    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal mengambil data",
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "message": "Berhasil mengambil data",
        "data":    webProfiles,
    })
}

func (w *WebProfileController) CreateWebProfile(ctx *gin.Context) {
    var webProfile models.WebProfile

    // Mengambil data JSON dari request body
    if err := ctx.ShouldBindJSON(&webProfile); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Format data tidak valid",
            "error":   err.Error(),
        })
        return
    }

    // Menyimpan data ke database
    if err := w.DB.Create(&webProfile).Error; err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal menambahkan dokumentasi",
            "error":   err.Error(),
        })
        return
    }

    ctx.JSON(http.StatusCreated, gin.H{
        "message": "Berhasil menambahkan dokumentasi",
        "data":    webProfile,
    })
}

func (w *WebProfileController) UpdateWebProfile(ctx *gin.Context) {
    var webProfile models.WebProfile

    id := ctx.Param("id")

    // Cek apakah data tersedia
    if err := w.DB.First(&webProfile, id).Error; err != nil {
        ctx.JSON(http.StatusNotFound, gin.H{
            "message": "Dokumentasi tidak ditemukan",
        })
        return
    }

    // Mengambil data baru dari request body
    var input models.WebProfile

    if err := ctx.ShouldBindJSON(&input); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Format data tidak valid",
            "error":   err.Error(),
        })
        return
    }

    // Update data
    if err := w.DB.Model(&webProfile).Updates(input).Error; err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal memperbarui dokumentasi",
            "error":   err.Error(),
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "message": "Berhasil memperbarui dokumentasi",
        "data":    webProfile,
    })
}