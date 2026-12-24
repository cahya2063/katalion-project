package models

import "gorm.io/gorm"

type Keluhan struct {
	gorm.Model
	Nama string `gorm:"type:varchar(20)" json:"nama"`
	Deskripsi string `gorm:"type:varchar" json:"deskripsi"`
}