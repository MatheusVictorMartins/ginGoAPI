package main

import (
	"github.com/MatheusVictorMartins/ginGoAPI.git/config"
	"github.com/MatheusVictorMartins/ginGoAPI.git/database"
	"github.com/MatheusVictorMartins/ginGoAPI.git/routes"
)

func main() {
	config.LoadEnv()
	database.ConectBD()
	routes.HandleRequests()
}
