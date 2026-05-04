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

func BuscaAlunoID(c *gin.Context) {
	var aluno models.Aluno
	id := c.Params.ByName("id")
	database.DB.First(&aluno, id)
	if aluno.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Aluno com id: " + id + " não encontrado"})
		return
	}
	c.JSON(http.StatusOK, aluno)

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

func DeletaAlunoBD(c *gin.Context) {
	var aluno models.Aluno
	id := c.Params.ByName("id")
	database.DB.Delete(&aluno, id)

	c.JSON(http.StatusOK, gin.H{"deleted": "Aluno com id: " + id + " deletado com sucesso!"})
}

func EditaAlunoBD(c *gin.Context) {
	var aluno models.Aluno
	id := c.Params.ByName("id")
	database.DB.First(&aluno, id)
	err := c.ShouldBindJSON(&aluno)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ERROR": err.Error()})
		return
	}
	database.DB.Model(&aluno).UpdateColumns(aluno)
	c.JSON(http.StatusOK, aluno)
}

func BuscaAlunoCPF(c *gin.Context) {
	var aluno models.Aluno
	cpf := c.Param("cpf")
	database.DB.Where(&models.Aluno{CPF: cpf}).First(&aluno)
	if aluno.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"ERROR": "Aluno com CPF: " + cpf + " não encontrado"})
		return
	}
	c.JSON(http.StatusOK, aluno)
}
