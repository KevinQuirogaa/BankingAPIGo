package service

import (
	"errors"
	"github/KevinQuirogaa/BankingAPIGo/contracts"
	"github/KevinQuirogaa/BankingAPIGo/models"
	dto "github/KevinQuirogaa/BankingAPIGo/models/DTO"
	"time"
)

// Inyectar la interfaz
type TransactionService struct {
	repo contracts.ITransaction
}

func NewTransactionService(repo contracts.ITransaction) *TransactionService {
	return &TransactionService{repo: repo}
}

// Servicio de CreateTransaction
func (s *TransactionService) CreateTransaction(t *models.TransactionModel) error {
	// Validaciones
	if t.Amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if t.Type != "deposit" && t.Type != "withdrawal" {
		return errors.New("type must be deposit or withdrawal")
	}
	if t.Currency != "COP" && t.Currency != "USD" && t.Currency != "EUR" {
		return errors.New("currency must be COP, USD or EUR")
	}

	// llamar el respositorio
	return s.repo.Save(t)
}

// Servicio ListTransactions
func (s *TransactionService) ListTransactions(fromStr, toStr string) ([]dto.TransactionResponse, error) {
	// Parsear fechas
	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		return nil, errors.New("fecha 'de' no válida, utilice AAAA-MM-DD")
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		return nil, errors.New("fecha 'hasta' no válida, utilice AAAA-MM-DD")
	}

	// Incluir hasta el final del día
	to = to.Add(24*time.Hour - time.Nanosecond)

	// Obtener transacciones
	txs, err := s.repo.FindByDateRange(from, to)
	if err != nil {
		return nil, err
	}

	// Calcular running_balance
	var res []dto.TransactionResponse
	var balance float64
	for i := len(txs) - 1; i >= 0; i-- {
		t := txs[i]
		if t.Type == "deposit" {
			balance += t.Amount
		} else {
			balance -= t.Amount
		}
		res = append([]dto.TransactionResponse{{
			ID:             t.ID,
			AccountID:      t.AccountID,
			Amount:         t.Amount,
			Currency:       t.Currency,
			Type:           t.Type,
			Description:    t.Description,
			CreatedAt:      t.CreatedAt,
			RunningBalance: balance,
		}}, res...)
	}
	return res, nil
}
