package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/guilhermeonrails/api-go-gin/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConectaComBancoDeDados() {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	stringDeConexao := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", host, user, password, dbname, port)

	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(postgres.Open(stringDeConexao))
		if err == nil {
			break
		}
		log.Printf("Aguardando banco de dados (tentativa %d/10)...", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Panic("Erro ao conectar com banco de dados: ", err)
	}

	DB.AutoMigrate(&models.Aluno{})
}
