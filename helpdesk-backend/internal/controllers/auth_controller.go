package controllers

import (
	"net/http"

	"helpdesk-backend/internal/models"
	"helpdesk-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService services.AuthService
}

func NewAuthController(s services.AuthService) *AuthController {
	return &AuthController{authService: s}
}

type registerInput struct {
	Nome  string             `json:"nome" binding:"required"`
	Email string             `json:"email" binding:"required,email"`
	Senha string             `json:"senha" binding:"required,min=6"`
	Tipo  models.TipoUsuario `json:"tipo"`
}

func (ctrl *AuthController) Register(c *gin.Context) {
	var input registerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	token, user, err := ctrl.authService.Register(input.Nome, input.Email, input.Senha, input.Tipo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"token":   token,
			"usuario": user,
		},
		"message": "usuário registrado com sucesso",
	})
}

type loginInput struct {
	Email string `json:"email" binding:"required,email"`
	Senha string `json:"senha" binding:"required"`
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	token, user, err := ctrl.authService.Login(input.Email, input.Senha)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token":   token,
			"usuario": user,
		},
		"message": "login realizado com sucesso",
	})
}
