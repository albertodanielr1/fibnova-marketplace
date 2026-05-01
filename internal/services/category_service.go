package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/repositories"
)

// CategoryService maneja la lógica de negocio de categorías
type CategoryService struct {
	categoryRepo *repositories.CategoryRepository
}

// NewCategoryService crea un nuevo servicio de categorías
func NewCategoryService() *CategoryService {
	return &CategoryService{
		categoryRepo: repositories.NewCategoryRepository(),
	}
}

// Create crea una nueva categoría para el tenant actual
func (s *CategoryService) Create(ctx context.Context, input models.CategoryInput) (*models.Category, error) {
	tenantID := database.GetTenant(ctx)
	if tenantID == "" {
		return nil, errors.New("tenant no identificado")
	}

	category := &models.Category{
		TenantID:    uuid.MustParse(tenantID),
		Name:        input.Name,
		Description: input.Description,
		ParentID:    input.ParentID,
		IsActive:    true,
	}

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

// GetAll obtiene todas las categorías del tenant actual
func (s *CategoryService) GetAll(ctx context.Context) ([]models.Category, error) {
	tenantID := database.GetTenant(ctx)
	if tenantID == "" {
		return nil, errors.New("tenant no identificado")
	}

	return s.categoryRepo.GetByTenantID(ctx, uuid.MustParse(tenantID))
}

// GetByID obtiene una categoría por su ID
func (s *CategoryService) GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error) {
	return s.categoryRepo.GetByID(ctx, id)
}

// Update actualiza una categoría existente
func (s *CategoryService) Update(ctx context.Context, id uuid.UUID, input models.CategoryInput) (*models.Category, error) {
	category, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verificar que pertenece al tenant actual
	tenantID := database.GetTenant(ctx)
	if category.TenantID.String() != tenantID {
		return nil, errors.New("categoría no encontrada")
	}

	category.Name = input.Name
	category.Description = input.Description
	category.ParentID = input.ParentID

	if err := s.categoryRepo.Update(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

// Delete marca una categoría como eliminada
func (s *CategoryService) Delete(ctx context.Context, id uuid.UUID) error {
	category, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	tenantID := database.GetTenant(ctx)
	if category.TenantID.String() != tenantID {
		return errors.New("categoría no encontrada")
	}

	return s.categoryRepo.Delete(ctx, id)
}