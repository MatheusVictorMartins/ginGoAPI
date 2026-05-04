package routes

import (
	"github.com/MatheusVictorMartins/ginGoAPI.git/controllers"
	"github.com/gin-gonic/gin"
)

func HandleRequests() {
	r := gin.Default()
	r.GET("/alunos", controllers.ExibeAlunos)
	r.GET("/:nome", controllers.Saudacao)
	r.POST("/alunos", controllers.AdicionaAlunoBD)
	r.Run()
}
