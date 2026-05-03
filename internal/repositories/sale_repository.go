package repositories

import (
	"context"

	"github.com/google/uuid"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/models"
)

// SaleRepository maneja operaciones de base de datos para ventas (POS)
type SaleRepository struct{}

// NewSaleRepository crea una nueva instancia del repositorio
func NewSaleRepository() *SaleRepository {
	return &SaleRepository{}
}

/**
 * Create crea una nueva venta en la base de datos
 * También crea los items de la venta y descuenta el stock
 * ctx: Contexto de la solicitud
 * sale: Datos de la venta a crear
 */
func (r *SaleRepository) Create(ctx context.Context, sale *models.Sale) error {
	// Obtener tenant del contexto para seguridad RLS
	tenantID := database.GetTenant(ctx)
	if tenantID == "" {
		// Usar el tenant del primer item como referencia
		if len(sale.Items) > 0 {
			// El tenant se obtiene de los items
		}
	}

	// Iniciar transacción para garantizar consistencia de datos
	tx, err := database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Crear la venta
	sale.ID = uuid.New()
	query := `
		INSERT INTO sales (id, tenant_id, total_amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING created_at, updated_at`

	err = tx.QueryRow(ctx, query,
		sale.ID,
		sale.TenantID,
		sale.TotalAmount,
		sale.Status,
	).Scan(&sale.CreatedAt, &sale.UpdatedAt)
	if err != nil {
		return err
	}

	// Crear los items de la venta y actualizar stock
	for _, item := range sale.Items {
		item.ID = uuid.New()
		item.SaleID = sale.ID

		// Insertar item de venta
		itemQuery := `
			INSERT INTO sale_items (id, sale_id, product_id, quantity, unit_price, subtotal, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
			RETURNING created_at`

		err = tx.QueryRow(ctx, itemQuery,
			item.ID,
			item.SaleID,
			item.ProductID,
			item.Quantity,
			item.UnitPrice,
			item.Subtotal,
		).Scan(&item.CreatedAt)
		if err != nil {
			return err
		}

		// Descontar stock del producto
		stockQuery := `
			UPDATE products 
			SET stock = stock - $1, updated_at = NOW()
			WHERE id = $2 AND stock >= $1`

		_, err = tx.Exec(ctx, stockQuery, item.Quantity, item.ProductID)
		if err != nil {
			return err
		}

		// Registrar movimiento de inventario
		movQuery := `
			INSERT INTO inventory_movements (id, tenant_id, product_id, movement_type, quantity, reference_type, reference_id, created_at)
			VALUES ($1, $2, $3, 'sale', $4, 'sale', $5, NOW())`

		_, err = tx.Exec(ctx, movQuery,
			uuid.New(),
			sale.TenantID,
			item.ProductID,
			-item.Quantity,
			sale.ID,
		)
		if err != nil {
			return err
		}
	}

	// Confirmar transacción
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

/**
 * GetByTenantID obtiene todas las ventas de un tenant
 * ctx: Contexto de la solicitud
 * tenantID: ID del tenant
 */
func (r *SaleRepository) GetByTenantID(ctx context.Context, tenantID uuid.UUID) ([]models.Sale, error) {
	query := `
		SELECT id, tenant_id, total_amount, status, customer_name, created_at, updated_at
		FROM sales 
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := database.Pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sales []models.Sale
	for rows.Next() {
		var s models.Sale
		err := rows.Scan(
			&s.ID,
			&s.TenantID,
			&s.TotalAmount,
			&s.Status,
			&s.CustomerName,
			&s.CreatedAt,
			&s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		sales = append(sales, s)
	}

	return sales, nil
}

/**
 * GetByID obtiene una venta específica con sus items
 * ctx: Contexto de la solicitud
 * id: ID de la venta
 */
func (r *SaleRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Sale, error) {
	query := `
		SELECT id, tenant_id, total_amount, status, customer_name, created_at, updated_at
		FROM sales 
		WHERE id = $1`

	var s models.Sale
	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&s.ID,
		&s.TenantID,
		&s.TotalAmount,
		&s.Status,
		&s.CustomerName,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Cargar los items de la venta
	itemsQuery := `
		SELECT id, sale_id, product_id, quantity, unit_price, subtotal, created_at
		FROM sale_items 
		WHERE sale_id = $1`

	rows, err := database.Pool.Query(ctx, itemsQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.SaleItem
		err := rows.Scan(
			&item.ID,
			&item.SaleID,
			&item.ProductID,
			&item.Quantity,
			&item.UnitPrice,
			&item.Subtotal,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		s.Items = append(s.Items, item)
	}

	return &s, nil
}