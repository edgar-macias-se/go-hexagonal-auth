package ports

import (
	"context"
	"time"
	"github.com/edgar-macias-se/auth-service/internal/core/domain"
)

type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error

	GetByEmail(ctx context.Context, id string) (*domain.User, error)

	GetByID(ctx context.Context, id string) (*domain.User, error)
}

// TokenRepository define cómo interactuamos con la base de datos temporal (Redis)
type TokenRepository interface {
    // SetToken guarda un token en la lista negra por un tiempo determinado (duration)
    SetToken(ctx context.Context, key string, value string, duration time.Duration) error
    
    // GetToken busca si un token existe
    GetToken(ctx context.Context, key string) (string, error)
}

type RefreshTokenRepository interface {
    Create(ctx context.Context, token *domain.RefreshToken) error
    GetByToken(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
    Revoke(ctx context.Context, tokenHash string) error // Para borrarlo si hace logout manual
}

type RateLimiterRepository interface {
    AllowRequest(ctx context.Context, key string, limit int) (bool, time.Duration, error)
    IncrementAttempts(ctx context.Context, key string, window time.Duration) (int64, error)
    ResetAttempts(ctx context.Context, key string) error
}
