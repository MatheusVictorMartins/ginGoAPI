package controllers

import (
	"net/http"

	"github.com/MatheusVictorMartins/ginGoAPI.git/database"
	"github.com/MatheusVictorMartins/ginGoAPI.git/models"
	"github.com/gin-gonic/gin"
)

func ExibeAlunos(c *gin.Context) {
	alunos := models.Alunos
	database.DB.Find(&alunos)
	c.JSON(200, alunos)
}

func Saudacao(c *gin.Context) {
	nome := c.Params.ByName("nome")
	c.JSON(http.StatusOK, gin.H{"API diz": "Olá " + nome + " tudo bem?"})
}

func AdicionaAlunoBD(c *gin.Context) {
	var aluno models.Aluno
	err := c.ShouldBind(&aluno)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&aluno)
	c.JSON(http.StatusOK, aluno)
}
