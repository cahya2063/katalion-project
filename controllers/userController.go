package controllers

import (
	"errors"
	"katalion-project/models"
	"katalion-project/validation"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserController struct {
    DB *gorm.DB
}

func NewUserController(db *gorm.DB) *UserController {
    return &UserController{
        DB: db,
    }
}

type AuthInputUser struct {
	Nik		 string `json:"nik" binding:"required,len=16,numeric"`
	Name     string `json:"name" binding:"required"`
	Role	 string `json:"role" binding:"required,oneof=siswa guru"`
	ParentName string `json:"parent_name"`
	Telephone string `json:"telephone" binding:"required,numeric"`
	Address string `json:"address"`
}

func (u *UserController) CreateUser(context *gin.Context){
	var input AuthInputUser

	//validation input
	err:= context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Validasi input gagal",
			"errors":  validation.ValidationError(err),
		})
		return
	}
	// is User Registered?
	var existingUser models.User

	err = u.DB.Where("nik = ?", input.Nik).First(&existingUser).Error

	if err == nil{
		context.JSON(http.StatusConflict, gin.H{
			"message": "NIK Sudah terdaftar",
		})
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
        context.JSON(http.StatusInternalServerError, gin.H{
            "error": "Gagal memeriksa data user",
        })
        return
    }

	user := models.User{
		Nik: input.Nik,
		Name: input.Name,
		Role: input.Role,
		ParentName: input.ParentName,
		Telephone: input.Telephone,
		Address : input.Address,

	}

	err = u.DB.Create(&user).Error

	if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{
            "error": "Gagal menyimpan user",
        })
        return
    }

    context.JSON(http.StatusCreated, gin.H{
        "message": "User berhasil didaftarkan",
        "data":    user,
    })
}