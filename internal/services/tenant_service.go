package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/repositories"
)

// TenantService maneja la lógica de negocio de tenants
type TenantService struct {
	tenantRepo *repositories.TenantRepository
}

// NewTenantService crea un nuevo servicio de tenants
func NewTenantService() *TenantService {
	return &TenantService{
		tenantRepo: repositories.NewTenantRepository(),
	}
}

// Create crea un nuevo tenant
func (s *TenantService) Create(ctx context.Context, input models.TenantInput) (*models.Tenant, error) {
	tenant := &models.Tenant{
		Name:     input.Name,
		Slug:     input.Slug,
		PlanID:   input.PlanID,
		IsActive: true,
	}

	if err := s.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	return tenant, nil
}

// GetByID obtiene un tenant por ID
func (s *TenantService) GetByID(ctx context.Context, id uuid.UUID) (*models.Tenant, error) {
	return s.tenantRepo.GetByID(ctx, id)
}

// GetBySlug obtiene un tenant por slug
func (s *TenantService) GetBySlug(ctx context.Context, slug string) (*models.Tenant, error) {
	return s.tenantRepo.GetBySlug(ctx, slug)
}

// GetAll obtiene todos los tenants activos
func (s *TenantService) GetAll(ctx context.Context) ([]models.Tenant, error) {
	return s.tenantRepo.GetAll(ctx)
}

// Update actualiza un tenant existente
func (s *TenantService) Update(ctx context.Context, id uuid.UUID, input models.TenantInput) (*models.Tenant, error) {
	tenant, err := s.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	tenant.Name = input.Name
	tenant.Slug = input.Slug
	tenant.PlanID = input.PlanID

	if err := s.tenantRepo.Update(ctx, tenant); err != nil {
		return nil, err
	}

	return tenant, nil
}

// GetSubscriptionPlan obtiene el plan de suscripción del tenant
func (s *TenantService) GetSubscriptionPlan(ctx context.Context, tenantID uuid.UUID) (*models.SubscriptionPlan, error) {
	tenant, err := s.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Aquí se podría implementar lógica para obtener el plan
	// Por ahora retornamos nil si no hay plan
	if tenant.PlanID == uuid.Nil {
		return nil, errors.New("el tenant no tiene un plan de suscripción")
	}

	// Esto es simplificado - en producción tendría su propio repositorio
	return nil, nil
}