package controllers

import (
	"net/http"
	"strconv"

	"biblioteca-mvc/dto"
	"biblioteca-mvc/services"

	"github.com/gin-gonic/gin"
)

type MemberController struct {
	service *services.MemberService
}

func NewMemberController() *MemberController {
	return &MemberController{service: services.NewMemberService()}
}

func (c *MemberController) Create(ctx *gin.Context) {
	var data dto.CreateMemberDTO
	if err := ctx.ShouldBindJSON(&data); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	member, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, member)
}

func (c *MemberController) GetAll(ctx *gin.Context) {
	members, err := c.service.GetAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, members)
}

func (c *MemberController) GetByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	member, err := c.service.GetByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "socio no encontrado"})
		return
	}
	ctx.JSON(http.StatusOK, member)
}

func (c *MemberController) Update(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
        return
    }

    var data dto.UpdateMemberDTO
    if err := ctx.ShouldBindJSON(&data); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    member, err := c.service.Update(uint(id), data)
    if err != nil {
        ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    ctx.JSON(http.StatusOK, member)
}

func (c *MemberController) Delete(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
        return
    }

    err = c.service.Delete(uint(id))
    if err != nil {
        if err.Error() == "no se puede eliminar el socio porque tiene préstamos activos" {
            ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
        } else {
            ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        }
        return
    }
    ctx.JSON(http.StatusNoContent, nil)
}