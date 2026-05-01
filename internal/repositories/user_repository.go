package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/models"
)

// UserRepository maneja operaciones de base de datos para usuarios
type UserRepository struct{}

// NewUserRepository crea una nueva instancia del repositorio
func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// Create crea un nuevo usuario en la base de datos
// Retorna el usuario creado o error
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, tenant_id, email, password_hash, full_name, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		RETURNING created_at, updated_at`

	user.ID = uuid.New()
	
	err := database.Pool.QueryRow(ctx, query,
		user.ID,
		user.TenantID,
		user.Email,
		user.PasswordHash,
		user.FullName,
		user.Role,
		user.IsActive,
	).Scan(&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return err
	}

	return nil
}

// GetByEmail busca un usuario por email
// Retorna el usuario o error si no existe
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, tenant_id, email, password_hash, full_name, role, is_active, last_login, created_at, updated_at
		FROM users 
		WHERE email = $1 AND is_active = true`

	var user models.User
	err := database.Pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.TenantID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Role,
		&user.IsActive,
		&user.LastLogin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("usuario no encontrado")
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetByID busca un usuario por ID
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, tenant_id, email, password_hash, full_name, role, is_active, last_login, created_at, updated_at
		FROM users 
		WHERE id = $1`

	var user models.User
	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.TenantID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Role,
		&user.IsActive,
		&user.LastLogin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("usuario no encontrado")
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdateLastLogin actualiza la fecha del último login
func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE users SET last_login = NOW() WHERE id = $1`
	_, err := database.Pool.Exec(ctx, query, id)
	return err
}

// GetByTenantID obtiene todos los usuarios de un tenant
func (r *UserRepository) GetByTenantID(ctx context.Context, tenantID uuid.UUID) ([]models.User, error) {
	query := `
		SELECT id, tenant_id, email, full_name, role, is_active, last_login, created_at, updated_at
		FROM users 
		WHERE tenant_id = $1
		ORDER BY created_at DESC`

	rows, err := database.Pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.TenantID,
			&user.Email,
			&user.FullName,
			&user.Role,
			&user.IsActive,
			&user.LastLogin,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}