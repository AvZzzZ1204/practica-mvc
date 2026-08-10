package routes

import (
    "biblioteca-mvc/controllers"
    "github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
    r := gin.Default()

    bookCtrl := controllers.NewBookController()
    memberCtrl := controllers.NewMemberController()
    loanCtrl := controllers.NewLoanController()

    api := r.Group("/api/v1")
    {
        // Libros
        api.POST("/books", bookCtrl.Create)
        api.GET("/books", bookCtrl.GetAll)
        api.GET("/books/:id", bookCtrl.GetByID)
        api.PUT("/books/:id", bookCtrl.Update)      
        api.DELETE("/books/:id", bookCtrl.Delete)   

        // Socios
        api.POST("/members", memberCtrl.Create)
        api.GET("/members", memberCtrl.GetAll)
        api.GET("/members/email/:email/loans", loanCtrl.GetActiveByEmail)
        api.GET("/members/:id/loans", loanCtrl.GetActiveByMember)   
        api.GET("/members/:id", memberCtrl.GetByID)
        api.PUT("/members/:id", memberCtrl.Update)
        api.DELETE("/members/:id", memberCtrl.Delete)

        // Préstamos
        api.POST("/loans", loanCtrl.Create)
        api.PUT("/loans/:id/return", loanCtrl.Return)
    }

    return r
}