package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/edgar-macias-se/auth-service/internal/config"
)

type RedisTokenStore struct {
	client *redis.Client
}

// NewRedisTokenStore conecta a Redis
func NewRedisTokenStore(cfg *config.Config) *RedisTokenStore {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	return &RedisTokenStore{client: client}
}

// SetToken guarda el token (Blacklist)
func (r *RedisTokenStore) SetToken(ctx context.Context, key string, value string, duration time.Duration) error {
	return r.client.Set(ctx, key, value, duration).Err()
}

// GetToken verifica si está en la lista negra
func (r *RedisTokenStore) GetToken(ctx context.Context, key string) (string, error) {
	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil // No existe (no está bloqueado)
	}
	return val, err
}
