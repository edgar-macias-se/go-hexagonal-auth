package services

import (
	"context"
	"errors"
	"log"
	"time"
	"fmt"

	"github.com/golang-jwt/jwt/v5"

	"github.com/edgar-macias-se/auth-service/internal/core/domain"
	"github.com/edgar-macias-se/auth-service/internal/core/ports"
	"github.com/edgar-macias-se/auth-service/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo ports.UserRepository
	tokenRepo ports.TokenRepository
	refreshRepo ports.RefreshTokenRepository
	rateLimiter ports.RateLimiterRepository	
	jwtSecret string
}

func NewAuthService(uRepo ports.UserRepository, tRepo ports.TokenRepository, rRepo ports.RefreshTokenRepository, rlRepo ports.RateLimiterRepository, secret string) *AuthService {
	return &AuthService{
		userRepo: uRepo,
		tokenRepo: tRepo,
		refreshRepo: rRepo,
		rateLimiter: rlRepo,
		jwtSecret: secret,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password, role string) error {
	if email == "" || password == "" {
		return errors.New("email and password are required");
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 14)

	if err != nil {
		log.Printf("Error hashing password: %y", err)
		return errors.New("internal server error")
	}

	user, err := domain.NewUser(email, string(hashedPassword), role)
	if err != nil {
		return err
	}

	err = s.userRepo.Save(ctx, user)
	if err != nil {
		return err
	}

	return nil
}
	

func (s *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	
	limitKey := fmt.Sprintf("login attempts: %s", email)
	const maxAttempts = 5
	const lockoutTime = 15 * time.Minute

	// 1. CHEQUEO DE SEGURIDAD (Antes de tocar la DB o el Hashing)
	allowed, ttl, err := s.rateLimiter.AllowRequest(ctx, limitKey, maxAttempts)
	if err != nil {
		return "", "", errors.New("internal server error")
	}
	if !allowed {
		// Mensaje amigable: "Intenta de nuevo en X minutos"
		return "", "", fmt.Errorf("too many login attempts. try again in %v", ttl.Round(time.Second))
	}
	//Buscamos el usuario en la base de datos
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// Por seguridad, no decimos "usuario no encontrado", decimos "credenciales inválidas"
		// para no dar pistas a los hackers.
		_, _ = s.rateLimiter.IncrementAttempts(ctx, limitKey, lockoutTime)
		return "","", errors.New("invalid credentials")
	}

	// Compara el HASH guardado vs la contraseña PLANA que acaban de enviar.
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		attempts, _ := s.rateLimiter.IncrementAttempts(ctx, limitKey, lockoutTime)
    // Opcional: Avisar cuántos intentos quedan
		remaining := maxAttempts - attempts

		return "", "", fmt.Errorf("invalid credentials %d attempts remaining", remaining)
	}

	_ = s.rateLimiter.ResetAttempts(ctx, limitKey)

	accessToken, err := s.generateJWT(user.ID.String(), user.Role)
	if err != nil {
		return "", "", err
	}

	refreshTokenString, err := utils.GenerateRandomString(32) // String aleatorio
  if err != nil {
      return "", "", err
  }

	refreshTokenEntity := &domain.RefreshToken{
        UserID:    user.ID,
        TokenHash: refreshTokenString, // Idealmente hasheado
        ExpiresAt: time.Now().Add(time.Hour * 24 * 7), // 7 días
  }

	err = s.refreshRepo.Create(ctx, refreshTokenEntity)
  if err != nil {
      return "", "", err
  }

	return accessToken, refreshTokenString, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, error) {
	// 1. Buscar el token en la BD
	token, err := s.refreshRepo.GetByToken(ctx, refreshToken)
	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	// 2. Verificar si expiró
	if time.Now().After(token.ExpiresAt) {
		return "", errors.New("refresh token expired")
	}

	// 3. Buscar al usuario dueño del token (para saber su Role)
	user, err := s.userRepo.GetByID(ctx, token.UserID.String())
	if err != nil {
		return "", errors.New("user not found")
	}

	// 4. Generar NUEVO Access Token
	newAccessToken, err := s.generateJWT(user.ID.String(), user.Role)
	if err != nil {
		return "", err
	}

	return newAccessToken, nil
}


// Helper privado para no repetir código de JWT
func (s *AuthService) generateJWT(userID, role string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"exp":  time.Now().Add(time.Minute * 15).Unix(), // 15 minutos
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// Logout añade el token a la lista negra
func (s *AuthService) Logout(ctx context.Context, tokenString string) error {
	// 1. Necesitamos parsear el token para saber cuándo expira ("exp")
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return errors.New("invalid token claims")
	}

	// 2. Calcular tiempo restante
	expFloat, ok := claims["exp"].(float64)
	if !ok {
		return errors.New("invalid expiration")
	}
	
    // Convertimos Unix timestamp a Time object
	expTime := time.Unix(int64(expFloat), 0)
	timeUntilExp := time.Until(expTime)

	// Si ya expiró, no hace falta guardarlo en Redis
	if timeUntilExp <= 0 {
		return nil
	}

	// 3. Guardar en Redis (Clave: Token, Valor: "blacklisted", Tiempo: Lo que falte)
	return s.tokenRepo.SetToken(ctx, tokenString, "blacklisted", timeUntilExp)
}
