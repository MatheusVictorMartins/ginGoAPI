package main

import (
	"github.com/MatheusVictorMartins/ginGoAPI.git/models"
	"github.com/MatheusVictorMartins/ginGoAPI.git/routes"
)

func main() {
	models.Alunos = []models.Aluno{
		{Nome: "Matheus", CPF: "00000000000", RG: "000000000"},
		{Nome: "Ana", CPF: "11111111111", RG: "111111111"},
	}
	routes.HandleRequests()
}
