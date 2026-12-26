package validation

import (
	"errors"
	"katalion-project/models"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

func ValidationErrorKonsultasi(err error) map[string]string {
    errorsMap := make(map[string]string)

    var validationErrors validator.ValidationErrors

    if !errors.As(err, &validationErrors) {
        errorsMap["general"] = err.Error()
        return errorsMap
    }

    for _, fieldErr := range validationErrors {
        field := fieldErr.Field()

        switch fieldErr.Tag() {
        case "required":
            errorsMap[field] = field + " wajib diisi"
		}
    }

    return errorsMap
}

func ValidationForeignKeyKonsultasi(db *gorm.DB, keluhanID uint, paketTerapiID uint, paketKonsultasiID uint, tesID uint) map[string]string {

    errorsMap := make(map[string]string)

    var count int64

    // Validasi Keluhan
    db.Model(&models.Keluhan{}).
        Where("id = ?", keluhanID).
        Count(&count)

    if count == 0 {
        errorsMap["keluhanID"] = "Keluhan tidak ditemukan"
    }

    // Validasi Paket Terapi
    db.Model(&models.PaketTerapi{}).
        Where("id = ?", paketTerapiID).
        Count(&count)

    if count == 0 {
        errorsMap["paketTerapiID"] = "Paket terapi tidak ditemukan"
    }

    // Validasi Paket Konsultasi
    db.Model(&models.PaketKonsultasi{}).
        Where("id = ?", paketKonsultasiID).
        Count(&count)

    if count == 0 {
        errorsMap["paketKonsultasiID"] = "Paket konsultasi tidak ditemukan"
    }

    // Validasi Tes
    db.Model(&models.Tes{}).
        Where("id = ?", tesID).
        Count(&count)

    if count == 0 {
        errorsMap["tesID"] = "Tes tidak ditemukan"
    }

    return errorsMap
}