package ports

import (
	"context"

	"github.com/edgar-macias-se/auth-service/internal/core/domain"
)

// ============================================================================
// SESSION REPOSITORY PORT
// ============================================================================
// Este es el "puerto" en arquitectura hexagonal.
// Define QUÉ operaciones necesita el dominio, pero NO cómo se implementan.
//
// Las implementaciones concretas (adapters) pueden ser:
// - DynamoDB (producción)
// - In-Memory (tests)
// - Redis (caché)
// - PostgreSQL (alternativa)

// SessionRepository define las operaciones de persistencia para sesiones
type SessionRepository interface {
	// Create crea una nueva sesión en el storage
	Create(ctx context.Context, session *domain.Session) error

	// GetByID obtiene una sesión por su ID
	GetByID(ctx context.Context, sessionID string) (*domain.Session, error)

	// Delete elimina una sesión por su ID
	Delete(ctx context.Context, sessionID string) error

	// GetByUserID obtiene todas las sesiones activas de un usuario
	// (útil para "cerrar todas las sesiones" o limitar sesiones concurrentes)
	GetByUserID(ctx context.Context, userID string) ([]*domain.Session, error)
}
