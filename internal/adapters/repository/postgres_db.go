package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/edgar-macias-se/auth-service/internal/config"
	"github.com/edgar-macias-se/auth-service/internal/core/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// PostgresRepository implementa la interfaz UserRepository
type PostgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository conecta a la BD y devuelve el repo
func NewPostgresRepository(cfg *config.Config) (*PostgresRepository, error) {
	// Construimos la cadena de conexión (DSN) usando nuestra config
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// AUTO-MIGRACIÓN: ¡Magia!
	// GORM mira tu estructura User y crea la tabla en Postgres automáticamente.
	// En producción esto se suele hacer con scripts SQL, pero para dev es genial.
	err = db.AutoMigrate(&domain.User{}, &domain.RefreshToken{})
	if err != nil {
		return nil, err
	}

	return &PostgresRepository{db: db}, nil
}

// Save usa GORM para guardar
func (repo *PostgresRepository) Save(ctx context.Context, user *domain.User) error {
	result := repo.db.WithContext(ctx).Create(user)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// GetByEmail usa GORM para buscar
func (repo *PostgresRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	// SELECT * FROM users WHERE email = ? LIMIT 1
	result := repo.db.WithContext(ctx).Where("email = ?", email).First(&user)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, result.Error
	}
	return &user, nil
}

// GetByID
func (repo *PostgresRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	result := repo.db.WithContext(ctx).Where("id = ?", id).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (repo *PostgresRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
    return repo.db.WithContext(ctx).Create(token).Error
}

func (repo *PostgresRepository) GetByToken(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
    var token domain.RefreshToken
    err := repo.db.WithContext(ctx).
        Where("token_hash = ?", tokenHash).
        Where("expires_at > ?", time.Now()). // Que no esté expirado
        First(&token).Error
    return &token, err
}

func (repo *PostgresRepository) Revoke(ctx context.Context, tokenHash string) error {
    // Hard delete o Soft delete? Haremos hard delete para limpiar
    return repo.db.WithContext(ctx).
        Where("token_hash = ?", tokenHash).
        Delete(&domain.RefreshToken{}).Error
}
