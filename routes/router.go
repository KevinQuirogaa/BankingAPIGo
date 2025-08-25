package routes

import (
	"github/KevinQuirogaa/BankingAPIGo/controller"
	"net/http"

	"github.com/gorilla/mux"
)

func NewRouter(tC *controller.TransactionController) http.Handler {
	route := mux.NewRouter()

	// POST /transactions
	route.HandleFunc("/transactions", tC.Create).Methods(http.MethodPost)

	// GET /transactions?from=YYYY-MM-DD&to=YYYY-MM-DD
	route.HandleFunc("/transactions", tC.List).Methods(http.MethodGet)

	return route
}
