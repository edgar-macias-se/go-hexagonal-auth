package domain

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken representa la "sesión" de larga duración
type RefreshToken struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uuid.UUID `gorm:"index"` // Clave foránea (quién es el dueño)
	TokenHash string    `gorm:"not null"` // Guardamos el hash, no el token crudo (seguridad)
	ExpiresAt time.Time
	CreatedAt time.Time
}
