package database

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Variable para almacenar la funcionalidad el ORM
var DB *gorm.DB

func Init() {

	// llamar el archivo .env
	if err := godotenv.Load(); err != nil {
		log.Println("No se encontro el archivo .env", err)
	}

	// DNS desde variables de entorno
	DNS := "host=" + os.Getenv("DB_HOST") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" port=" + os.Getenv("DB_PORT") +
		" sslmode=" + os.Getenv("DB_SSLMODE")

	// Conexion a la DB
	var err error

	DB, err = gorm.Open(postgres.Open(DNS), &gorm.Config{})

	if err != nil {
		log.Fatal("La conexion a la DB ha fallado:", err)
	}

	log.Println("DB conectado exitoxamente")
}
