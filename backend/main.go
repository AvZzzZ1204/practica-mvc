package main

import (
    "biblioteca-mvc/config"
    "biblioteca-mvc/models"
    "biblioteca-mvc/routes"

    "github.com/gin-gonic/gin"
)

func main() {
    // Inicializar DB
    config.InitDB()

    // Migrar modelos
    config.DB.AutoMigrate(&models.Book{}, &models.Member{}, &models.Loan{})

    // Configurar router (rutas API)
    r := routes.SetupRouter()

    // Servir archivos estáticos del frontend (assets)
    r.Static("/assets", "./static/assets")

    // Servir index.html en la raíz
    r.GET("/", func(c *gin.Context) {
        c.File("./static/index.html")
    })

    // Fallback para SPA (Vue Router)
    r.NoRoute(func(c *gin.Context) {
        c.File("./static/index.html")
    })

    // Iniciar servidor
    r.Run(":8080")
}