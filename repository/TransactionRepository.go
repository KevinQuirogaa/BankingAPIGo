package repository

import (
	"github/KevinQuirogaa/BankingAPIGo/contracts"
	"github/KevinQuirogaa/BankingAPIGo/models"
	"time"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

// Constructor
func NewTransactionRepository(db *gorm.DB) contracts.ITransaction {
	return &TransactionRepository{db: db}
}

// Implementa la interfaz Save
func (repo *TransactionRepository) Save(transaction *models.TransactionModel) error {
	return repo.db.Create(transaction).Error
}

// Implementar la interfaz FindByDateRange
func (r *TransactionRepository) FindByDateRange(from, to time.Time) ([]models.TransactionModel, error) {
	var txs []models.TransactionModel
	err := r.db.
		Where("created_at BETWEEN ? AND ?", from, to).
		Order("created_at DESC").
		Find(&txs).Error
	return txs, err
}
