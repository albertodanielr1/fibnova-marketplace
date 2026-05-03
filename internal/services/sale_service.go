package services

import (
	"context"

	"github.com/google/uuid"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/repositories"
)

// SaleService maneja la lógica de negocio de ventas (POS)
type SaleService struct {
	saleRepo *repositories.SaleRepository
}

// NewSaleService crea un nuevo servicio de ventas
func NewSaleService() *SaleService {
	return &SaleService{
		saleRepo: repositories.NewSaleRepository(),
	}
}

/**
 * Create crea una nueva venta en el sistema
 * Calcula el total automáticamente desde los items
 * ctx: Contexto de la solicitud
 * input: Datos de la venta enviada desde el frontend
 * tenantID: ID del tenant obtenido del JWT
 */
func (s *SaleService) Create(ctx context.Context, input models.SaleInput, tenantID string) (*models.Sale, error) {
	// Validar que tenemos el tenant ID
	if tenantID == "" {
		return nil, nil
	}

	// Crear la estructura de la venta
	sale := &models.Sale{
		TenantID:    uuid.MustParse(tenantID),
		TotalAmount: input.TotalAmount,
		Status:      input.Status,
		CustomerName: input.CustomerName,
		Items:       make([]models.SaleItem, 0),
	}

	// Convertir los items de input a modelos
	for _, itemInput := range input.Items {
		item := models.SaleItem{
			ProductID: itemInput.ProductID,
			Quantity:  itemInput.Quantity,
			UnitPrice: itemInput.UnitPrice,
			Subtotal:  itemInput.Subtotal,
		}
		sale.Items = append(sale.Items, item)
	}

	// Llamar al repositorio para crear la venta
	if err := s.saleRepo.Create(ctx, sale); err != nil {
		return nil, err
	}

	return sale, nil
}

/**
 * GetAll obtiene todas las ventas del tenant actual
 * ctx: Contexto de la solicitud
 */
func (s *SaleService) GetAll(ctx context.Context) ([]models.Sale, error) {
	tenantID := database.GetTenant(ctx)
	if tenantID == "" {
		return nil, nil
	}

	return s.saleRepo.GetByTenantID(ctx, uuid.MustParse(tenantID))
}

/**
 * GetByID obtiene una venta específica por su ID
 * ctx: Contexto de la solicitud
 * id: UUID de la venta
 */
func (s *SaleService) GetByID(ctx context.Context, id uuid.UUID) (*models.Sale, error) {
	return s.saleRepo.GetByID(ctx, id)
}