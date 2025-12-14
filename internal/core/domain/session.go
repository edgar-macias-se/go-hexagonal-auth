package domain

import (
	"time"
)

// ============================================================================
// SESSION DOMAIN MODEL
// ============================================================================
// Este es el modelo de dominio para sesiones de autenticación.
// Siguiendo arquitectura hexagonal, este modelo NO depende de ninguna
// infraestructura externa (DynamoDB, Redis, etc).

// Session representa una sesión de autenticación de usuario
type Session struct {
	SessionID string    `json:"session_id"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Data      string    `json:"data,omitempty"` // JSON adicional (metadata, permisos, etc)
}

// NewSession crea una nueva sesión con valores por defecto
func NewSession(userID string, ttlHours int) *Session {
	now := time.Now()
	
	return &Session{
		SessionID: generateSessionID(),
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(time.Duration(ttlHours) * time.Hour),
	}
}

// IsExpired verifica si la sesión ha expirado
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsValid verifica si la sesión es válida
func (s *Session) IsValid() bool {
	return s.SessionID != "" && 
	       s.UserID != "" && 
	       !s.IsExpired()
}

// ExpiresAtUnix retorna el timestamp Unix de expiración (para DynamoDB TTL)
func (s *Session) ExpiresAtUnix() int64 {
	return s.ExpiresAt.Unix()
}

// generateSessionID genera un ID único para la sesión
// En producción, usa crypto/rand para UUIDs más seguros
func generateSessionID() string {
	// Por ahora usamos timestamp + random
	// En producción: usar github.com/google/uuid
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString genera una cadena aleatoria de longitud n
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
