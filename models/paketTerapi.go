package models

import "gorm.io/gorm"

type PaketTerapi struct {
	gorm.Model
	Pertemuan string `gorm:"type:varchar(20)" json:"pertemuan"`
	Harga int32 `json:"harga"`
}