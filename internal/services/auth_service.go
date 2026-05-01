package services

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"fibnova-marketplace/internal/config"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/repositories"
)

// AuthService maneja la lógica de autenticación
type AuthService struct {
	userRepo *repositories.UserRepository
	cfg      *config.Config
}

// NewAuthService crea un nuevo servicio de autenticación
func NewAuthService(cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo: repositories.NewUserRepository(),
		cfg:      cfg,
	}
}

// Login autentica un usuario y retorna un JWT
// Retorna token y datos del usuario o error
func (s *AuthService) Login(ctx context.Context, input models.LoginInput) (*models.LoginResponse, error) {
	// Buscar usuario por email
	user, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, errors.New("credenciales inválidas")
	}

	// Verificar contraseña
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, errors.New("credenciales inválidas")
	}

	// Verificar que el usuario esté activo
	if !user.IsActive {
		return nil, errors.New("cuenta desactivada")
	}

	// Actualizar último login
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		// No falla el login si no se puede actualizar
	}

	// Generar JWT
	token, err := s.generateToken(user)
	if err != nil {
		return nil, errors.New("error al generar token")
	}

	return &models.LoginResponse{
		Token: token,
		User: models.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			FullName:  user.FullName,
			Role:      user.Role,
			TenantID:  user.TenantID,
		},
	}, nil
}

// Register crea un nuevo usuario
func (s *AuthService) Register(ctx context.Context, input models.UserInput, tenantID string) (*models.UserResponse, error) {
	// Hash de la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("error al procesar contraseña")
	}

	// Crear usuario
	user := &models.User{
		TenantID:     uuid.MustParse(tenantID),
		Email:        input.Email,
		PasswordHash: string(hashedPassword),
		FullName:     input.FullName,
		Role:         input.Role,
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, errors.New("error al crear usuario")
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      user.Role,
		TenantID:  user.TenantID,
	}, nil
}

// generateToken genera un JWT para el usuario
func (s *AuthService) generateToken(user *models.User) (string, error) {
	// Configurar expiración
	expirationTime := time.Now().Add(time.Hour * time.Duration(s.cfg.JWTExpirationHours))

	// Crear claims usando jwt.RegisteredClaims directamente
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(expirationTime),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "fibnova-marketplace",
		Subject:   user.ID.String(),
	}

	// Crear token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":   user.ID.String(),
		"tenant_id": user.TenantID.String(),
		"email":     user.Email,
		"role":      user.Role,
		"exp":       claims.ExpiresAt,
		"iat":       claims.IssuedAt,
		"iss":       claims.Issuer,
	})

	// Firmar token
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

// HashPassword genera el hash de una contraseña
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword verifica si una contraseña coincide con su hash
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}