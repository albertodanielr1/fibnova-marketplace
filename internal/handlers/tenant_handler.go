package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/services"
)

// TenantHandler maneja los endpoints de tenants
type TenantHandler struct {
	tenantService *services.TenantService
}

// NewTenantHandler crea un nuevo handler de tenants
func NewTenantHandler(tenantService *services.TenantService) *TenantHandler {
	return &TenantHandler{tenantService: tenantService}
}

// GetAll endpoint para obtener todos los tenants
// GET /api/tenants
func (h *TenantHandler) GetAll(c *gin.Context) {
	tenants, err := h.tenantService.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_obtener_tenants",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tenants": tenants})
}

// GetByID endpoint para obtener un tenant por ID
// GET /api/tenants/:id
func (h *TenantHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	tenant, err := h.tenantService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "tenant_no_encontrado",
			Message: "El tenant no existe",
		})
		return
	}

	c.JSON(http.StatusOK, tenant)
}

// GetBySlug endpoint para obtener un tenant por slug
// GET /api/tenants/slug/:slug
func (h *TenantHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "slug_requerido",
			Message: "El slug es requerido",
		})
		return
	}

	tenant, err := h.tenantService.GetBySlug(c.Request.Context(), slug)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "tenant_no_encontrado",
			Message: "El tenant no existe",
		})
		return
	}

	c.JSON(http.StatusOK, tenant)
}

// Create endpoint para crear un nuevo tenant (solo admin plataforma)
// POST /api/tenants
func (h *TenantHandler) Create(c *gin.Context) {
	var input models.TenantInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	tenant, err := h.tenantService.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_crear_tenant",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, tenant)
}

// Update endpoint para actualizar un tenant
// PUT /api/tenants/:id
func (h *TenantHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	var input models.TenantInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	tenant, err := h.tenantService.Update(c.Request.Context(), id, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_actualizar",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, tenant)
}