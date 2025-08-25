package contracts

import (
	"github/KevinQuirogaa/BankingAPIGo/models"
	"time"
)

type ITransaction interface {
	Save(transaction *models.TransactionModel) error
	FindByDateRange(from, to time.Time) ([]models.TransactionModel, error)
}
