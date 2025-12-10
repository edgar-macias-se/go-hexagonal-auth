package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/edgar-macias-se/auth-service/internal/core/domain"
)

// MemoryRepository es nuestra base de datos falsa.
type MemoryRepository struct {
	users map[string]*domain.User // El mapa donde guardamos usuarios (Email -> Usuario)
	mu    sync.RWMutex            // La llave del baño (Semáforo de seguridad)
}

// NewMemoryRepository crea una nueva instancia vacía.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		users: make(map[string]*domain.User),
		mu:    sync.RWMutex{},
	}
}

// Save guarda el usuario en el mapa.
func (repo *MemoryRepository) Save(ctx context.Context, user *domain.User) error {
	repo.mu.Lock()         // 🔒 CIERRO LA PUERTA: Nadie más puede tocar el mapa.
	defer repo.mu.Unlock() // 🔓 AL SALIR, ABRO LA PUERTA (defer se ejecuta al final de la función).

	// Verificamos si ya existe
	if _, exists := repo.users[user.Email]; exists {
		return errors.New("user already exists")
	}

	// Guardamos al usuario
	repo.users[user.Email] = user
	return nil
}

// GetByEmail busca un usuario.
func (repo *MemoryRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	repo.mu.RLock()         // 🔒 LECTURA SEGURA: Permite que muchos lean, pero nadie escriba.
	defer repo.mu.RUnlock() // 🔓 Libera el bloqueo de lectura.

	user, exists := repo.users[email]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// GetByID (Necesario para cumplir el contrato, aunque no lo usemos hoy)
func (repo *MemoryRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return nil, errors.New("not implemented yet")
}
