package database

import (
	"fmt"
	"log"

	"github.com/MatheusVictorMartins/ginGoAPI.git/config"
	"github.com/MatheusVictorMartins/ginGoAPI.git/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConectBD() {
	// Getting env values
	user := config.GetEnv("DB_USER")
	password := config.GetEnv("DB_PASSWORD")
	owner := config.GetEnv("DB_OWNER")
	stringConexao := fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=5432 sslmode=disable", user, password, owner)
	DB, err = gorm.Open(postgres.Open(stringConexao), &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao conectar ao banco de dados: ", err)
	}

	DB.AutoMigrate(&models.Aluno{})
}
