package database

import (
	"fmt"
	"log"
	"os"

	"helpdesk-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalf("Falha ao conectar no banco de dados: %v\n", err)
	}

	log.Println("Conectado ao PostgreSQL com sucesso!")

	// Executa as migrations
	err = db.AutoMigrate(&models.User{}, &models.Chamado{}, &models.Mensagem{})
	if err != nil {
		log.Fatalf("Falha ao rodar migrations: %v\n", err)
	}

	log.Println("Migrations executadas com sucesso!")
	DB = db
}
