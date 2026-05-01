package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/models"
)

// CategoryRepository maneja operaciones de base de datos para categorías
type CategoryRepository struct{}

// NewCategoryRepository crea una nueva instancia del repositorio
func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{}
}

// Create crea una nueva categoría en la base de datos
func (r *CategoryRepository) Create(ctx context.Context, category *models.Category) error {
	query := `
		INSERT INTO categories (id, tenant_id, name, description, parent_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING created_at, updated_at`

	category.ID = uuid.New()

	err := database.Pool.QueryRow(ctx, query,
		category.ID,
		category.TenantID,
		category.Name,
		category.Description,
		category.ParentID,
		category.IsActive,
	).Scan(&category.CreatedAt, &category.UpdatedAt)

	return err
}

// GetByTenantID obtiene todas las categorías de un tenant
func (r *CategoryRepository) GetByTenantID(ctx context.Context, tenantID uuid.UUID) ([]models.Category, error) {
	query := `
		SELECT id, tenant_id, name, description, parent_id, is_active, created_at, updated_at
		FROM categories 
		WHERE tenant_id = $1 AND is_active = true
		ORDER BY name`

	rows, err := database.Pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		err := rows.Scan(
			&c.ID,
			&c.TenantID,
			&c.Name,
			&c.Description,
			&c.ParentID,
			&c.IsActive,
			&c.CreatedAt,
			&c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, nil
}

// GetByID busca una categoría por ID
func (r *CategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error) {
	query := `
		SELECT id, tenant_id, name, description, parent_id, is_active, created_at, updated_at
		FROM categories 
		WHERE id = $1`

	var c models.Category
	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.TenantID,
		&c.Name,
		&c.Description,
		&c.ParentID,
		&c.IsActive,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("categoría no encontrada")
	}

	return &c, err
}

// Update actualiza una categoría existente
func (r *CategoryRepository) Update(ctx context.Context, category *models.Category) error {
	query := `
		UPDATE categories 
		SET name = $1, description = $2, parent_id = $3, is_active = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at`

	return database.Pool.QueryRow(ctx, query,
		category.Name,
		category.Description,
		category.ParentID,
		category.IsActive,
		category.ID,
	).Scan(&category.UpdatedAt)
}

// Delete marca una categoría como inactiva
func (r *CategoryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE categories SET is_active = false, updated_at = NOW() WHERE id = $1`
	_, err := database.Pool.Exec(ctx, query, id)
	return err
}

// GetTree obtiene categorías en estructura de árbol
func (r *CategoryRepository) GetTree(ctx context.Context, tenantID uuid.UUID) ([]models.Category, error) {
	return r.GetByTenantID(ctx, tenantID)
}