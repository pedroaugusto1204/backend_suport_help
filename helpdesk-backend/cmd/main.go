package main

import (
	"log"
	"os"

	"helpdesk-backend/internal/controllers"
	"helpdesk-backend/internal/middlewares"
	"helpdesk-backend/internal/repositories"
	"helpdesk-backend/internal/services"
	"helpdesk-backend/pkg/database"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if os.Getenv("GIN_MODE") != "release" {
		err := godotenv.Load()
		if err != nil {
			log.Println("Aviso: arquivo .env não encontrado, procurando variáveis de sistema.")
		}
	}

	database.ConnectDB()

	// Repositories
	userRepo := repositories.NewUserRepository(database.DB)
	chamadoRepo := repositories.NewChamadoRepository(database.DB)
	mensagemRepo := repositories.NewMensagemRepository(database.DB)

	// Services
	authService := services.NewAuthService(userRepo)
	chamadoService := services.NewChamadoService(chamadoRepo)
	mensagemService := services.NewMensagemService(mensagemRepo, chamadoRepo)

	// Controllers
	authController := controllers.NewAuthController(authService)
	chamadoController := controllers.NewChamadoController(chamadoService)
	mensagemController := controllers.NewMensagemController(mensagemService)

	r := gin.Default()

	// CORS Middleware
	r.Use(middlewares.CORSMiddleware())

	api := r.Group("/")
	{
		authRoutes := api.Group("/auth")
		{
			authRoutes.POST("/register", authController.Register)
			authRoutes.POST("/login", authController.Login)
		}

		protected := api.Group("/")
		protected.Use(middlewares.AuthMiddleware())
		{
			chamados := protected.Group("/chamados")
			{
				chamados.GET("", chamadoController.GetChamados)
				chamados.GET("/:id", chamadoController.GetChamado)
				chamados.POST("", chamadoController.CreateChamado)
				
				chamados.PUT("/:id/status", middlewares.RoleMiddleware("tecnico"), chamadoController.UpdateStatus)
				chamados.PUT("/:id/assumir", middlewares.RoleMiddleware("tecnico"), chamadoController.AssumirChamado)

				chamados.GET("/:id/mensagens", mensagemController.GetMensagens)
				chamados.POST("/:id/mensagens", mensagemController.CreateMensagem)
				chamados.PUT("/:id/ler", mensagemController.MarkRead)
			}
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Servidor rodando na porta %s...\n", port)
	r.Run(":" + port)
}
