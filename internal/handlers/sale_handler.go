package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/services"
)

// SaleHandler maneja los endpoints de ventas (POS)
type SaleHandler struct {
	saleService *services.SaleService
}

// NewSaleHandler crea un nuevo handler de ventas
func NewSaleHandler(saleService *services.SaleService) *SaleHandler {
	return &SaleHandler{saleService: saleService}
}

/**
 * Create endpoint para crear una nueva venta (desde el POS)
 * POST /api/sales
 * Requiere autenticación
 */
func (h *SaleHandler) Create(c *gin.Context) {
	var input models.SaleInput

	// Bind y mostrar qué datos llegaron
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Datos recibidos: %+v", input)
		log.Printf("Error de binding: %v", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	log.Printf("Venta recibida - Total: %.2f, Items: %d, Status: %s", input.TotalAmount, len(input.Items), input.Status)
	for i, item := range input.Items {
		log.Printf("  Item %d: product_id=%s, quantity=%d, price=%.2f", i, item.ProductID, item.Quantity, item.UnitPrice)
	}

	// Validar que hay al menos un item
	if len(input.Items) == 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: "La venta debe tener al menos un producto",
		})
		return
	}

	// Si no se especifica status, usar "completed"
	if input.Status == "" {
		input.Status = "completed"
	}

	// Obtener el tenant ID desde el contexto del JWT
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error",
			Message: "No se pudo identificar el tenant",
		})
		return
	}

	// Llamar al servicio para crear la venta
	sale, err := h.saleService.Create(c.Request.Context(), input, tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_crear_venta",
			Message: err.Error(),
		})
		return
	}

	if sale == nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error",
			Message: "No se pudo crear la venta",
		})
		return
	}

	c.JSON(http.StatusCreated, sale)
}

/**
 * GetAll endpoint para obtener todas las ventas del tenant
 * GET /api/sales
 * Requiere autenticación
 */
func (h *SaleHandler) GetAll(c *gin.Context) {
	sales, err := h.saleService.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_obtener_ventas",
			Message: err.Error(),
		})
		return
	}

	if sales == nil {
		sales = []models.Sale{}
	}

	c.JSON(http.StatusOK, gin.H{"sales": sales})
}

/**
 * GetByID endpoint para obtener una venta específica
 * GET /api/sales/:id
 * Requiere autenticación
 */
func (h *SaleHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	sale, err := h.saleService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "venta_no_encontrada",
			Message: "La venta no existe",
		})
		return
	}

	c.JSON(http.StatusOK, sale)
}