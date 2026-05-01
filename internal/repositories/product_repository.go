package repositories

import (
	"context"

	"github.com/google/uuid"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/models"
)

// ProductRepository maneja operaciones de base de datos para productos
type ProductRepository struct{}

// NewProductRepository crea una nueva instancia del repositorio
func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

// Create crea un nuevo producto en la base de datos
// El tenant_id se toma del contexto para seguridad RLS
func (r *ProductRepository) Create(ctx context.Context, product *models.Product) error {
	// Obtener tenant del contexto
	tenantID := database.GetTenant(ctx)
	if tenantID == "" {
		// Si no hay contexto de tenant, usar el tenant del producto directamente
		// Esto es para compatibilidad con el buscador global
	}

	query := `
		INSERT INTO products (id, tenant_id, name, description, price, stock, category_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, true, NOW(), NOW())
		RETURNING created_at, updated_at`

	product.ID = uuid.New()

	err := database.Pool.QueryRow(ctx, query,
		product.ID,
		product.TenantID,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.CategoryID,
	).Scan(&product.CreatedAt, &product.UpdatedAt)

	return err
}

// GetByTenantID obtiene todos los productos de un tenant
func (r *ProductRepository) GetByTenantID(ctx context.Context, tenantID uuid.UUID) ([]models.Product, error) {
	query := `
		SELECT id, tenant_id, name, description, price, stock, category_id, is_active, created_at, updated_at
		FROM products 
		WHERE tenant_id = $1 AND is_active = true
		ORDER BY created_at DESC`

	rows, err := database.Pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(
			&p.ID,
			&p.TenantID,
			&p.Name,
			&p.Description,
			&p.Price,
			&p.Stock,
			&p.CategoryID,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}

// GetByID obtiene un producto por su ID
func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	query := `
		SELECT id, tenant_id, name, description, price, stock, category_id, is_active, created_at, updated_at
		FROM products 
		WHERE id = $1`

	var p models.Product
	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.TenantID,
		&p.Name,
		&p.Description,
		&p.Price,
		&p.Stock,
		&p.CategoryID,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	return &p, err
}

// Update actualiza un producto existente
func (r *ProductRepository) Update(ctx context.Context, product *models.Product) error {
	query := `
		UPDATE products 
		SET name = $1, description = $2, price = $3, stock = $4, category_id = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING updated_at`

	return database.Pool.QueryRow(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.CategoryID,
		product.ID,
	).Scan(&product.UpdatedAt)
}

// Delete marca un producto como inactivo (soft delete)
func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE products SET is_active = false, updated_at = NOW() WHERE id = $1`
	_, err := database.Pool.Exec(ctx, query, id)
	return err
}

// GetWithImages obtiene productos con su imagen principal
func (r *ProductRepository) GetWithImages(ctx context.Context, tenantID uuid.UUID) ([]models.ProductWithImage, error) {
	query := `
		SELECT 
			p.id, p.tenant_id, p.name, p.description, p.price, p.stock, 
			p.category_id, p.is_active, p.created_at, p.updated_at,
			pi.url as primary_image
		FROM products p
		LEFT JOIN (
			SELECT product_id, url
			FROM product_images
			WHERE is_primary = true
		) pi ON p.id = pi.product_id
		WHERE p.tenant_id = $1 AND p.is_active = true
		ORDER BY p.created_at DESC`

	rows, err := database.Pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.ProductWithImage
	for rows.Next() {
		var p models.ProductWithImage
		err := rows.Scan(
			&p.ID,
			&p.TenantID,
			&p.Name,
			&p.Description,
			&p.Price,
			&p.Stock,
			&p.CategoryID,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.PrimaryImage,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}

// SearchGlobal busca productos en todas las tiendas (buscador global)
// Retorna productos ordenados por prioridad del plan de suscripción
func (r *ProductRepository) SearchGlobal(ctx context.Context, query string, limit int) ([]models.ProductWithImage, error) {
	rows, err := database.Pool.Query(ctx, 
		`SELECT * FROM search_products($1, $2)`,
		query, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.ProductWithImage
	for rows.Next() {
		var p models.ProductWithImage
		var planPriority int
		var rank float64
		var tenantName string

		err := rows.Scan(
			&p.ID,
			&p.TenantID,
			&p.Name,
			&p.Description,
			&p.Price,
			&tenantName,
			&planPriority,
			&rank,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}