package middlewares

import (
	"net/http"
	"strings"

	"helpdesk-backend/pkg/auth"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "token não fornecido"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "formato de token inválido"})
			c.Abort()
			return
		}

		claims, err := auth.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "token inválido ou expirado"})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID.String())
		c.Set("userTipo", claims.Tipo)
		c.Next()
	}
}

func RoleMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userTipo, exists := c.Get("userTipo")
		if !exists || userTipo.(string) != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "acesso negado"})
			c.Abort()
			return
		}
		c.Next()
	}
}
