package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/edgar-macias-se/auth-service/internal/core/ports"
)

// AuthMiddleware es nuestro guardia de seguridad.
func AuthMiddleware(secret string, tokenRepo ports.TokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Obtener el token del encabezado (Authorization: Bearer <token>)
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort() // 🛑 ¡ALTO! No dejes pasar a nadie más.
			return
		}

		// El formato debe ser "Bearer <token>". Quitamos el "Bearer "
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		
		val, _ := tokenRepo.GetToken(c,tokenString)
		if val != "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is blacklisted (logged out)"})
			c.Abort()
			return
		}

		if tokenString == authHeader { // Si no tenía "Bearer ", está mal formado
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			c.Abort()
			return
		}

		secretKey := []byte(secret)

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Validar que el algoritmo sea el que esperamos (HMAC)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return secretKey, nil
		})

		// 3. Revisar si hubo error o si el token es inválido
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// 4. Extraer datos (Claims) y pasarlos al siguiente nivel
		// Si el token es válido, sacamos el ID del usuario y lo guardamos en el contexto
		// para que el controlador sepa QUIÉN es el usuario.
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// "sub" es donde guardamos el ID en el login
			c.Set("userID", claims["sub"])
			c.Set("role", claims["role"])
		}

		// ✅ ¡Pase usted!
		c.Next()
	}
}
