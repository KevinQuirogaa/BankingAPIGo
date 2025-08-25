package models

import "gorm.io/gorm"

type TransactionModel struct {
	gorm.Model
	AccountID   uint    `gorm:"index;not null"`
	Amount      float64 `gorm:"type:numeric(12,2);not null"`
	Currency    string  `gorm:"type:varchar(3);not null"`
	Type        string  `gorm:"type:varchar(20);not null"`
	Description string  `gorm:"type:text"`
}
