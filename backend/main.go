package main

import (
	"biblioteca-mvc/config"
	"biblioteca-mvc/models"
	"biblioteca-mvc/routes"
)

func main() {
	// Inicializar DB
	config.InitDB()

	// Migrar modelos
	config.DB.AutoMigrate(&models.Book{}, &models.Member{}, &models.Loan{})

	// Configurar router
	r := routes.SetupRouter()

	// Iniciar servidor
	r.Run(":8080")
}