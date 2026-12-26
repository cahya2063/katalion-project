package models

import (
	"time"

	"gorm.io/gorm"
)

type Konsultasi struct {
	gorm.Model
	NamaOrtu          string `gorm:"type:varchar(30);column:namaOrtu;" json:"namaOrtu"`
	NamaAnak          string `gorm:"type:varchar(50);column:namaAnak;" json:"namaAnak"`
	NamaPanggilanAnak string `gorm:"type:varchar(20);column:namaPanggilanAnak;" json:"namaPanggilanAnak"`
	Agama             string `gorm:"type:varchar(20);" json:"agama"`
	Tempat            string `gorm:"type:varchar(30);" json:"tempat"`
	TanggalLahir      time.Time `gorm:"column:tanggalLahir;" json:"tanggalLahir"`
	Alamat			  string `gorm:"type:text;" json:"alamat"`
	NoHP 			  string `gorm:"type:varchar(15);column:noHP;" json:"noHP"`

	KeluhanID 		  uint `gorm:"column:keluhanID;" json:"keluhanID"`
	PaketTerapiID 	  uint `gorm:"column:paketTerapiID;" json:"PaketTerapiID"`
	PaketKonsultasiID uint `gorm:"column:paketKonsultasiID;" json:"PaketKonsultasiID"`
	TesID 			  uint `gorm:"column:tesID;" json:"tesID"`
	
	Keluhan Keluhan `gorm:"foreignKey:KeluhanID;references:ID" json:"keluhan"`
	PaketTerapi PaketTerapi `gorm:"foreignKey:PaketTerapiID;references:ID" json:"paketTerapi"`
	PaketKonsultasi PaketKonsultasi `gorm:"foreignKey:PaketKonsultasiID;references:ID" json:"paketKonsultasi"`
	Tes Tes `gorm:"foreignKey:TesID;references:ID" json:"tes"`
}