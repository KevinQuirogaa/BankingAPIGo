package main

import (
	"github/KevinQuirogaa/BankingAPIGo/controller"
	"github/KevinQuirogaa/BankingAPIGo/database"
	"github/KevinQuirogaa/BankingAPIGo/models"
	"github/KevinQuirogaa/BankingAPIGo/repository"
	"github/KevinQuirogaa/BankingAPIGo/routes"
	"github/KevinQuirogaa/BankingAPIGo/service"
	"net/http"
)

func main() {

	// Inicializar DB
	database.Init()
	db := database.DB

	// Migrar los modelos
	database.DB.AutoMigrate(models.AccountModel{}, models.TransactionModel{})

	// Inyectar dependencias
	repo := repository.NewTransactionRepository(db)
	svc := service.NewTransactionService(repo)
	ctrl := controller.NewTransactionController(svc)

	// Crear router
	router := routes.NewRouter(ctrl)

	// Arrancar servidor
	http.ListenAndServe(":3000", router)
}
