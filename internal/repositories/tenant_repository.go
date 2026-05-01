package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/models"
)

// TenantRepository maneja operaciones de base de datos para tenants
type TenantRepository struct{}

// NewTenantRepository crea una nueva instancia del repositorio
func NewTenantRepository() *TenantRepository {
	return &TenantRepository{}
}

// Create crea un nuevo tenant en la base de datos
func (r *TenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	query := `
		INSERT INTO tenants (id, name, slug, plan_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING created_at, updated_at`

	tenant.ID = uuid.New()

	err := database.Pool.QueryRow(ctx, query,
		tenant.ID,
		tenant.Name,
		tenant.Slug,
		tenant.PlanID,
		tenant.IsActive,
	).Scan(&tenant.CreatedAt, &tenant.UpdatedAt)

	return err
}

// GetByID busca un tenant por ID
func (r *TenantRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Tenant, error) {
	query := `
		SELECT id, name, slug, plan_id, is_active, created_at, updated_at
		FROM tenants 
		WHERE id = $1`

	var t models.Tenant
	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&t.ID,
		&t.Name,
		&t.Slug,
		&t.PlanID,
		&t.IsActive,
		&t.CreatedAt,
		&t.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("tenant no encontrado")
	}

	return &t, err
}

// GetBySlug busca un tenant por slug (URL amigable)
func (r *TenantRepository) GetBySlug(ctx context.Context, slug string) (*models.Tenant, error) {
	query := `
		SELECT id, name, slug, plan_id, is_active, created_at, updated_at
		FROM tenants 
		WHERE slug = $1`

	var t models.Tenant
	err := database.Pool.QueryRow(ctx, query, slug).Scan(
		&t.ID,
		&t.Name,
		&t.Slug,
		&t.PlanID,
		&t.IsActive,
		&t.CreatedAt,
		&t.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("tenant no encontrado")
	}

	return &t, err
}

// GetAll obtiene todos los tenants activos
func (r *TenantRepository) GetAll(ctx context.Context) ([]models.Tenant, error) {
	query := `
		SELECT id, name, slug, plan_id, is_active, created_at, updated_at
		FROM tenants 
		WHERE is_active = true
		ORDER BY name`

	rows, err := database.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []models.Tenant
	for rows.Next() {
		var t models.Tenant
		err := rows.Scan(
			&t.ID,
			&t.Name,
			&t.Slug,
			&t.PlanID,
			&t.IsActive,
			&t.CreatedAt,
			&t.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}

	return tenants, nil
}

// Update actualiza un tenant existente
func (r *TenantRepository) Update(ctx context.Context, tenant *models.Tenant) error {
	query := `
		UPDATE tenants 
		SET name = $1, slug = $2, plan_id = $3, is_active = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at`

	return database.Pool.QueryRow(ctx, query,
		tenant.Name,
		tenant.Slug,
		tenant.PlanID,
		tenant.IsActive,
		tenant.ID,
	).Scan(&tenant.UpdatedAt)
}