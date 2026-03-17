package controllers

import (
	"net/http"

	"helpdesk-backend/internal/models"
	"helpdesk-backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChamadoController struct {
	chamadoService services.ChamadoService
}

func NewChamadoController(s services.ChamadoService) *ChamadoController {
	return &ChamadoController{chamadoService: s}
}

func (ctrl *ChamadoController) GetChamados(c *gin.Context) {
	userID := c.GetString("userID")
	tipo := c.GetString("userTipo")

	status := c.Query("status")
	prioridade := c.Query("prioridade")
	categoria := c.Query("categoria")

	chamados, err := ctrl.chamadoService.GetChamados(userID, tipo, status, prioridade, categoria)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    chamados,
		"message": "chamados recuperados com sucesso",
	})
}

func (ctrl *ChamadoController) GetChamado(c *gin.Context) {
	id := c.Param("id")
	
	chamado, err := ctrl.chamadoService.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": err.Error()})
		return
	}

	userID := c.GetString("userID")
	tipo := c.GetString("userTipo")
	if tipo == string(models.TipoUsuarioComum) && chamado.UsuarioID.String() != userID {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "acesso negado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    chamado,
		"message": "chamado recuperado com sucesso",
	})
}

type createChamadoInput struct {
	Titulo     string `json:"titulo" binding:"required"`
	Descricao  string `json:"descricao" binding:"required"`
	Categoria  string `json:"categoria" binding:"required"`
	Prioridade string `json:"prioridade" binding:"required"`
}

func (ctrl *ChamadoController) CreateChamado(c *gin.Context) {
	var input createChamadoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	userIDStr := c.GetString("userID")
	userID, _ := uuid.Parse(userIDStr)

	chamado := &models.Chamado{
		Titulo:     input.Titulo,
		Descricao:  input.Descricao,
		Categoria:  models.Categoria(input.Categoria),
		Prioridade: models.Prioridade(input.Prioridade),
		UsuarioID:  userID,
	}

	if err := ctrl.chamadoService.Create(chamado); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    chamado,
		"message": "chamado criado com sucesso",
	})
}

type updateStatusInput struct {
	Status string `json:"status" binding:"required"`
}

func (ctrl *ChamadoController) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var input updateStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	if err := ctrl.chamadoService.UpdateStatus(id, input.Status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    nil,
		"message": "status atualizado com sucesso",
	})
}

func (ctrl *ChamadoController) AssumirChamado(c *gin.Context) {
	id := c.Param("id")
	tecnicoID := c.GetString("userID")

	if err := ctrl.chamadoService.Assumir(id, tecnicoID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    nil,
		"message": "chamado assumido com sucesso",
	})
}
