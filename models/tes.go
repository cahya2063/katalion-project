package models

import "gorm.io/gorm"

type Tes struct {
	gorm.Model
	JenisTes string `gorm:"type:varchar(20);column:jenisTes;" json:"jenisTes"`
	Harga int32 `json:"harga"`
}