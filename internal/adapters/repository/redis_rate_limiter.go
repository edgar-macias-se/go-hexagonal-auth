package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/edgar-macias-se/auth-service/internal/config"
)

type RedisRateLimiter struct {
	client *redis.Client
}

func NewRedisRateLimiter(cfg *config.Config) *RedisRateLimiter {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	return &RedisRateLimiter{client: client}
}

// AllowRequest revisa si el contador superó el límite
func (r *RedisRateLimiter) AllowRequest(ctx context.Context, key string, limit int) (bool, time.Duration, error) {
	attempts, err := r.client.Get(ctx, key).Int()
	if err == redis.Nil {
		return true, 0, nil // No hay registros, pase usted
	}
	if err != nil {
		return false, 0, err
	}

	if attempts >= limit {
        // Obtenemos cuánto tiempo falta para desbloquearse (TTL)
		ttl, _ := r.client.TTL(ctx, key).Result()
		return false, ttl, nil
	}

	return true, 0, nil
}

// IncrementAttempts suma un fallo
func (r *RedisRateLimiter) IncrementAttempts(ctx context.Context, key string, window time.Duration) (int64, error) {
	// INCR suma 1. Si no existe, crea la clave con valor 1.
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}

	// Si es el primer fallo, le ponemos fecha de caducidad (la ventana de tiempo)
	if count == 1 {
		r.client.Expire(ctx, key, window)
	}

	return count, nil
}

func (r *RedisRateLimiter) ResetAttempts(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}
