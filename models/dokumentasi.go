package models

import "gorm.io/gorm"

type Dokumentasi struct {
	gorm.Model
	Kegiatan_id uint `json:"kegiatan_id"`
	File string `gorm:"type:varchar(50)" json:"file"`

	Kegiatan WebProfile `gorm:"foreignKey:Kegiatan_id;references:ID" json:"kegiatan"`
}