package controllers

import (
	"net/http"

	"helpdesk-backend/internal/models"
	"helpdesk-backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MensagemController struct {
	mensagemService services.MensagemService
}

func NewMensagemController(s services.MensagemService) *MensagemController {
	return &MensagemController{mensagemService: s}
}

type createMensagemInput struct {
	Mensagem string `json:"mensagem" binding:"required"`
}

func (ctrl *MensagemController) CreateMensagem(c *gin.Context) {
	chamadoID := c.Param("id")
	userIDStr := c.GetString("userID")
	tipo := c.GetString("userTipo")

	var input createMensagemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	chamadoUUID, err := uuid.Parse(chamadoID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "ID de chamado inválido"})
		return
	}

	userUUID, _ := uuid.Parse(userIDStr)

	mensagem := &models.Mensagem{
		ChamadoID: chamadoUUID,
		UsuarioID: userUUID,
		Mensagem:  input.Mensagem,
	}

	if err := ctrl.mensagemService.Create(mensagem, chamadoID, userIDStr, tipo); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    mensagem,
		"message": "mensagem enviada com sucesso",
	})
}

func (ctrl *MensagemController) GetMensagens(c *gin.Context) {
	chamadoID := c.Param("id")
	userID := c.GetString("userID")
	tipo := c.GetString("userTipo")

	mensagens, err := ctrl.mensagemService.FindByChamadoID(chamadoID, userID, tipo)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    mensagens,
		"message": "mensagens recuperadas com sucesso",
	})
}
func (ctrl *MensagemController) MarkRead(c *gin.Context) {
	chamadoID := c.Param("id")
	userID := c.GetString("userID")

	if err := ctrl.mensagemService.MarkRead(chamadoID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "mensagens marcadas como lidas"})
}
