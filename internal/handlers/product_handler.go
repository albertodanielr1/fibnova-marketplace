package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/services"
)

// ProductHandler maneja los endpoints de productos
type ProductHandler struct {
	productService *services.ProductService
}

// NewProductHandler crea un nuevo handler de productos
func NewProductHandler(productService *services.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

// Create endpoint para crear un producto
// POST /api/products
func (h *ProductHandler) Create(c *gin.Context) {
	var input models.ProductInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	// Obtener tenant_id del contexto
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error",
			Message: "tenant no identificado",
		})
		return
	}

	product, err := h.productService.Create(c.Request.Context(), input, tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_crear_producto",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, product)
}

// GetAll endpoint para obtener todos los productos del tenant
// GET /api/products
func (h *ProductHandler) GetAll(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	products, err := h.productService.GetAll(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_obtener_productos",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": products})
}

// GetByID endpoint para obtener un producto específico
// GET /api/products/:id
func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	tenantID := c.GetString("tenant_id")
	product, err := h.productService.GetByID(c.Request.Context(), id, tenantID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "producto_no_encontrado",
			Message: "El producto no existe",
		})
		return
	}

	c.JSON(http.StatusOK, product)
}

// Update endpoint para actualizar un producto
// PUT /api/products/:id
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	var input models.ProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	tenantID := c.GetString("tenant_id")
	product, err := h.productService.Update(c.Request.Context(), id, input, tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_actualizar",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, product)
}

// Delete endpoint para eliminar un producto
// DELETE /api/products/:id
func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	tenantID := c.GetString("tenant_id")
	if err := h.productService.Delete(c.Request.Context(), id, tenantID); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_eliminar",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Producto eliminado correctamente",
	})
}

// GetWithImages endpoint para obtener productos con imágenes
// GET /api/products/with-images
func (h *ProductHandler) GetWithImages(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	products, err := h.productService.GetWithImages(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_obtener_productos",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": products})
}

// SearchGlobal endpoint para búsqueda global (público)
// GET /api/public/products/search?q=...
func (h *ProductHandler) SearchGlobal(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "parametro_requerido",
			Message: "El parámetro 'q' es requerido",
		})
		return
	}

	products, err := h.productService.SearchGlobal(c.Request.Context(), query, 20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_busqueda",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":   query,
		"results": products,
	})
}