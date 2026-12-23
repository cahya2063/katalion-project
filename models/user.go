package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Nik		 string `json:"nik"`
	Name	 string `json:"name"`
	Role     string `json:"role"`
	ParentName string `json:"parent_name"`
	Telephone string `json:"telephone"`
	Address string `json:"address"`
}
