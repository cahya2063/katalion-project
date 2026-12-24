package models

import "gorm.io/gorm"

type Dokumentasi struct {
	gorm.Model
	KegiatanID uint `gorm:"column:kegiatanID;" json:"kegiatanID"`
	File string `gorm:"type:varchar(50)" json:"file"`

	Kegiatan WebProfile `gorm:"foreignKey:KegiatanID;references:ID" json:"-"`
}