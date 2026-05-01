package services

import (
	"context"

	"github.com/google/uuid"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/repositories"
)

// ProductService maneja la lógica de negocio de productos
type ProductService struct {
	productRepo *repositories.ProductRepository
}

// NewProductService crea un nuevo servicio de productos
func NewProductService() *ProductService {
	return &ProductService{
		productRepo: repositories.NewProductRepository(),
	}
}

// Create crea un nuevo producto para el tenant actual
func (s *ProductService) Create(ctx context.Context, input models.ProductInput, tenantID string) (*models.Product, error) {
	if tenantID == "" {
		return nil, nil
	}

	product := &models.Product{
		TenantID:    uuid.MustParse(tenantID),
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		CategoryID:  input.CategoryID,
		IsActive:    true,
	}

	if err := s.productRepo.Create(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// GetAll obtiene todos los productos del tenant actual
func (s *ProductService) GetAll(ctx context.Context, tenantID string) ([]models.Product, error) {
	if tenantID == "" {
		return nil, nil
	}

	return s.productRepo.GetByTenantID(ctx, uuid.MustParse(tenantID))
}

// GetByID obtiene un producto por su ID
func (s *ProductService) GetByID(ctx context.Context, id uuid.UUID, tenantID string) (*models.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verificar que el producto pertenece al tenant actual
	if tenantID != "" && product.TenantID.String() != tenantID {
		return nil, nil
	}

	return product, nil
}

// Update actualiza un producto existente
func (s *ProductService) Update(ctx context.Context, id uuid.UUID, input models.ProductInput, tenantID string) (*models.Product, error) {
	if tenantID == "" {
		return nil, nil
	}

	// Primero obtener el producto para verificar que pertenece al tenant
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verificar que el producto pertenece al tenant actual
	if product.TenantID.String() != tenantID {
		return nil, nil
	}

	// Actualizar campos
	product.Name = input.Name
	product.Description = input.Description
	product.Price = input.Price
	product.Stock = input.Stock
	product.CategoryID = input.CategoryID

	if err := s.productRepo.Update(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// Delete marca un producto como eliminado
func (s *ProductService) Delete(ctx context.Context, id uuid.UUID, tenantID string) error {
	if tenantID == "" {
		return nil
	}

	// Verificar propiedad del producto
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if product.TenantID.String() != tenantID {
		return nil
	}

	return s.productRepo.Delete(ctx, id)
}

// GetWithImages obtiene productos con sus imágenes
func (s *ProductService) GetWithImages(ctx context.Context, tenantID string) ([]models.ProductWithImage, error) {
	if tenantID == "" {
		return nil, nil
	}

	return s.productRepo.GetWithImages(ctx, uuid.MustParse(tenantID))
}

// SearchGlobal busca productos en todas las tiendas (buscador público)
func (s *ProductService) SearchGlobal(ctx context.Context, query string, limit int) ([]models.ProductWithImage, error) {
	if limit <= 0 {
		limit = 20
	}

	return s.productRepo.SearchGlobal(ctx, query, limit)
}