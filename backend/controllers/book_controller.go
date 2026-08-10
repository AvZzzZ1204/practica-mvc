package controllers

import (
	"net/http"
	"strconv"

	"biblioteca-mvc/dto"
	"biblioteca-mvc/services"

	"github.com/gin-gonic/gin"
)

type BookController struct {
	service *services.BookService
}

func NewBookController() *BookController {
	return &BookController{service: services.NewBookService()}
}

func (c *BookController) Create(ctx *gin.Context) {
	var data dto.CreateBookDTO
	if err := ctx.ShouldBindJSON(&data); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	book, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, book)
}

func (c *BookController) GetAll(ctx *gin.Context) {
	books, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, books)
}

func (c *BookController) GetByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	book, err := c.service.GetByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "libro no encontrado"})
		return
	}
	ctx.JSON(http.StatusOK, book)
}

func (c *BookController) Update(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
        return
    }

    var data dto.UpdateBookDTO
    if err := ctx.ShouldBindJSON(&data); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    book, err := c.service.Update(uint(id), data)
    if err != nil {
        ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, book)
}

func (c *BookController) Delete(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
        return
    }

    err = c.service.Delete(uint(id))
    if err != nil {
        // Mensajes de error específicos para el frontend
        if err.Error() == "no se puede eliminar el libro porque tiene préstamos activos" {
            ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
        } else {
            ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        }
        return
    }
    ctx.JSON(http.StatusNoContent, nil)
}