package ports

import (
	"context"
)

type AuthService interface {
	Login(ctx context.Context, email, password string) (string, string, error)

	Register(ctx context.Context, email, password, role string) error

	Logout(ctx context.Context, token string) error

	Refresh(ctx context.Context, refreshToken string) (string, error)
}
