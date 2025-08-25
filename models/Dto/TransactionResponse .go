package Dto

import "time"

type TransactionResponse struct {
	ID             uint      `json:"id"`
	AccountID      uint      `json:"account_id"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Type           string    `json:"type"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	RunningBalance float64   `json:"running_balance"`
}
