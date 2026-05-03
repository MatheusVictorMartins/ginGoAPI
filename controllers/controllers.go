package controllers

import (
	"net/http"

	"github.com/MatheusVictorMartins/ginGoAPI.git/models"
	"github.com/gin-gonic/gin"
)

func ExibeAlunos(c *gin.Context) {
	c.JSON(200, models.Alunos)
}

func Saudacao(c *gin.Context) {
	nome := c.Params.ByName("nome")
	c.JSON(http.StatusOK, gin.H{"API diz": "Olá " + nome + " tudo bem?"})
}
