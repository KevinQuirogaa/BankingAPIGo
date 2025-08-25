package models

import (
	"gorm.io/gorm"
)

type AccountModel struct {
	gorm.Model
	Name string `gorm:"type:varchar(255)"`
}
