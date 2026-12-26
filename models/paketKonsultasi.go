package models

import "gorm.io/gorm"

type PaketKonsultasi struct {
	gorm.Model
	Kategori string `gorm:"type:varchar(20);" json:"kategori"`
	Harga int32 `json:"harga"`
}