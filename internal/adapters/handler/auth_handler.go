package handler

import (
	"net/http"
	"strings"

	"github.com/edgar-macias-se/auth-service/internal/core/ports"
	"github.com/gin-gonic/gin"
)

// AuthHandler es el encargado de manejar las peticiones web.
// Necesita acceso al Servicio (AuthService) para pasarle el trabajo.
type AuthHandler struct {
	authService ports.AuthService
}

// NewAuthHandler constructor
func NewAuthHandler(service ports.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: service,
	}
}

// registerRequest define qué esperamos recibir del usuario (El DTO).
// Las etiquetas `binding` son validaciones automáticas de Gin. ¡Seguridad gratis!
type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`    // Valida que sea un email real
	Password string `json:"password" binding:"required,min=6"` // Mínimo 6 caracteres
	Role     string `json:"role" binding:"required"`
}

// Register es la función que Gin ejecutará cuando alguien llame a la ruta.
// `c *gin.Context` es la "bandeja" del mesero. Trae el pedido y lleva la respuesta.
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest

	// 1. Decodificar y Validar el JSON (BindJSON)
	// Gin intenta leer el JSON que envió el usuario y meterlo en la variable `req`.
	// Si el email es inválido o falta el password, devuelve error automáticamente.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Llamar al Servicio (El Chef)
	// Le pasamos el contexto de Gin (c) por si la petición se cancela.
	err := h.authService.Register(c, req.Email, req.Password, req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 3. Responder al usuario (Éxito)
	c.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
}

// loginRequest es el formulario para entrar.
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login maneja la petición HTTP de inicio de sesión.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest

	// 1. Validar JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Llamar al servicio
	accessToken, refreshToken, err := h.authService.Login(c, req.Email, req.Password)
	if err != nil {
		// Si falla, suele ser 401 Unauthorized
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 3. Devolver el token
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken, "refresh_token": refreshToken})
}

// Estructura para recibir el pedido de refresco
type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	accessToken, err := h.authService.Refresh(c, req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

// GetProfile es una ruta protegida. Solo entra quien tenga token.
func (h *AuthHandler) GetProfile(c *gin.Context) {
	// Recuperamos el ID que el Middleware guardó en el contexto
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")

	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome to the VIP area!",
		"user_id": userID,
		"role":    role,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// Obtenemos el token directamente del header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token required"})
		return
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	err := h.authService.Logout(c, tokenString)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Logout failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}
