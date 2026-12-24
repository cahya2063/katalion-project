package models

import (
	"time"

	"gorm.io/gorm"
)

type WebProfile struct {
	gorm.Model
	NamaKegiatan string `gorm:"column:namaKegiatan;type:varchar(100)" json:"namaKegiatan"`
	Tanggal      time.Time `json:"tanggal"`
	Deskripsi    string `gorm:"type:varchar(250)" json:"deskripsi"`

	Dokumentasi []Dokumentasi `gorm:"foreignKey:KegiatanID" json:"dokumentasi"`
}