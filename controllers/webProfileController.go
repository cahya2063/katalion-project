package controllers

import (
	"katalion-project/models"
	"katalion-project/validation"
	"net/http"
	"time"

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

type AuthInputDokumentasi struct {
    KegiatanID uint `json:"kegiatanID" binding:"required"`
    File string `json:"file" binding:"required"`
}

type AuthInputWebProfile struct {
	NamaKegiatan	string `json:"namaKegiatan" binding:"required"`
	Tanggal     time.Time `json:"tanggal" binding:"required"`
	Deskripsi	 string `json:"deskripsi" binding:"required"`
    Dokumentasi  []AuthInputDokumentasi  `json:"dokumentasi"`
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
    var input AuthInputWebProfile

    // Mengambil data JSON dari request body
    if err := ctx.ShouldBindJSON(&input); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "success": false,
            "message": "Validasi input gagal",
            "errors":  validation.ValidationErrorWebProfile(err),
        })
        return
    }

    // Mapping dokumentasi
    var dokumentasi []models.Dokumentasi

    for _, item := range input.Dokumentasi {
        dokumentasi = append(dokumentasi, models.Dokumentasi{
            KegiatanID: item.KegiatanID,
            File: item.File,
        })
    }

    webProfile := models.WebProfile{
        NamaKegiatan : input.NamaKegiatan,
        Tanggal : input.Tanggal,
        Deskripsi : input.Deskripsi,
        Dokumentasi:  dokumentasi,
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
    var input AuthInputWebProfile

    if err := ctx.ShouldBindJSON(&input); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "success": false,
            "message": "Format data tidak valid",
            "errors":  validation.ValidationErrorWebProfile(err),
        })
        return
    }

     // Menjalankan database transaction
    err := w.DB.Transaction(func(tx *gorm.DB) error {

        // Update data kegiatan
        if err := tx.Model(&webProfile).Updates(map[string]interface{}{
            "namaKegiatan": input.NamaKegiatan,
            "tanggal":       input.Tanggal,
            "deskripsi":     input.Deskripsi,
        }).Error; err != nil {
            return err
        }

        // Hapus dokumentasi lama
        if err := tx.Where(`"kegiatanID" = ?`, webProfile.ID).
            Delete(&models.Dokumentasi{}).Error; err != nil {
            return err
        }

        // Mapping dokumentasi baru
        var dokumentasi []models.Dokumentasi

        for _, item := range input.Dokumentasi {
            dokumentasi = append(dokumentasi, models.Dokumentasi{
                KegiatanID: webProfile.ID,
                File:       item.File,
            })
        }

        // Simpan dokumentasi baru
        if len(dokumentasi) > 0 {
            if err := tx.Create(&dokumentasi).Error; err != nil {
                return err
            }
        }

        return nil
    })

    // Cek hasil transaction
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal memperbarui kegiatan",
            "error": err.Error(),
        })
        return
    }

    // Ambil kembali data beserta dokumentasinya
    if err := w.DB.Preload("Dokumentasi").First(&webProfile, id).Error; err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal mengambil data terbaru",
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "message": "Berhasil memperbarui dokumentasi",
        "data":    webProfile,
    })
}