package controller

import (
	"encoding/json"
	"github/KevinQuirogaa/BankingAPIGo/models"
	"github/KevinQuirogaa/BankingAPIGo/service"
	"net/http"
)

type TransactionController struct {
	svc *service.TransactionService
}

// Inyectar el servicio
func NewTransactionController(s *service.TransactionService) *TransactionController {
	return &TransactionController{svc: s}
}

// Create POST /transactions
func (c *TransactionController) Create(w http.ResponseWriter, r *http.Request) {
	var tx models.TransactionModel

	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	// llamar el servicio
	if err := c.svc.CreateTransaction(&tx); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Respuesta exitosa
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tx)
}

// ListDate GET /transactions
func (c *TransactionController) List(w http.ResponseWriter, r *http.Request) {

	// Obtener los datos del "from" y "to"
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	// validar que no esten vacios los parametros
	if from == "" && to == "" {
		http.Error(w, "Los parámetros de consulta 'desde' y 'hasta' son obligatorios", http.StatusBadRequest)
		return
	}

	list, err := c.svc.ListTransactions(from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Respuesta exitosa
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}
