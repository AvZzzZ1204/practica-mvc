package controllers

import (
	"net/http"
	"strconv"

	"biblioteca-mvc/dto"
	"biblioteca-mvc/services"
	"biblioteca-mvc/config"
    "biblioteca-mvc/models"

	"github.com/gin-gonic/gin"
)

type LoanController struct {
	service *services.LoanService
}

func NewLoanController() *LoanController {
	return &LoanController{service: services.NewLoanService()}
}

func (c *LoanController) Create(ctx *gin.Context) {
	var data dto.CreateLoanDTO
	if err := ctx.ShouldBindJSON(&data); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	loan, err := c.service.CreateLoan(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, loan)
}

func (c *LoanController) Return(ctx *gin.Context) {
    // Extraer ID de la URL
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID de préstamo inválido"})
        return
    }

    // Leer el cuerpo (solo return_date)
    var data dto.ReturnLoanDTO
    if err := ctx.ShouldBindJSON(&data); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Llamar al servicio con el ID de la URL y la fecha (opcional)
    loan, err := c.service.ReturnLoan(uint(id), data.ReturnDate)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, loan)
}

func (c *LoanController) GetActiveByMember(ctx *gin.Context) {
	memberID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID de socio inválido"})
		return
	}

	loans, err := c.service.GetActiveLoansByMember(uint(memberID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, loans)
}

func (c *LoanController) GetActiveByEmail(ctx *gin.Context) {
    email := ctx.Param("email")
    if email == "" {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "email requerido"})
        return
    }

    // Buscar socio por email
    var member models.Member
    if err := config.DB.Where("email = ?", email).First(&member).Error; err != nil {
        ctx.JSON(http.StatusNotFound, gin.H{"error": "socio no encontrado"})
        return
    }

    loans, err := c.service.GetActiveLoansByMember(member.ID)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, loans)
}