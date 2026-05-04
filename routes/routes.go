package routes

import (
	"github.com/MatheusVictorMartins/ginGoAPI.git/controllers"
	"github.com/gin-gonic/gin"
)

func HandleRequests() {
	r := gin.Default()
	r.GET("/alunos", controllers.ExibeAlunos)
	r.GET("/alunos/:id", controllers.BuscaAlunoID)
	r.GET("/:nome", controllers.Saudacao)
	r.POST("/alunos", controllers.AdicionaAlunoBD)
	r.PATCH("/alunos/:id", controllers.EditaAlunoBD)
	r.DELETE("/alunos/:id", controllers.DeletaAlunoBD)
	r.GET("/alunos/cpf/:cpf", controllers.BuscaAlunoCPF)
	r.Run()
}
