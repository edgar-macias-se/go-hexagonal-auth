package main

import (
	"log"

	"github.com/edgar-macias-se/auth-service/internal/adapters/handler"
	"github.com/edgar-macias-se/auth-service/internal/adapters/middleware"
	"github.com/edgar-macias-se/auth-service/internal/adapters/repository"
	"github.com/edgar-macias-se/auth-service/internal/core/services"
	"github.com/edgar-macias-se/auth-service/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("No se pudo cargar la configuración: %v", err)
	}

	repo, err := repository.NewPostgresRepository(cfg)
	if err != nil {
		log.Fatalf("No se pudo conectar a la base de datos: %v", err)
	}

	tokenRepo := repository.NewRedisTokenStore(cfg)
	rateLimiterRepo := repository.NewRedisRateLimiter(cfg)
	
	authService := services.NewAuthService(repo, tokenRepo, repo,rateLimiterRepo, cfg.JWTSecret)
	authHandler := handler.NewAuthHandler(authService)

	router := gin.Default() // Crea un router con configuraciones por defecto (logs, recovery)

	// GRUPO PÚBLICO (Cualquiera entra)
	public := router.Group("/auth")
	{
		public.POST("/register", authHandler.Register)
		public.POST("/login", authHandler.Login)
		public.POST("/refresh", authHandler.Refresh)
		public.POST("/logout", authHandler.Logout)
	}

	protected := router.Group("/api")
	// Aquí instalamos el Middleware. Afecta a todas las rutas de este grupo.
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret, tokenRepo))
	{
		protected.GET("/profile", authHandler.GetProfile)
	}

	if err := router.Run(":" + cfg.Port); err != nil {
        log.Fatalf("❌ Falló al iniciar el servidor: %v", err)
  }

}
