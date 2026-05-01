package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/services"
)

// CategoryHandler maneja los endpoints de categorías
type CategoryHandler struct {
	categoryService *services.CategoryService
}

// NewCategoryHandler crea un nuevo handler de categorías
func NewCategoryHandler(categoryService *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// Create endpoint para crear una categoría
// POST /api/categories
func (h *CategoryHandler) Create(c *gin.Context) {
	var input models.CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	category, err := h.categoryService.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_crear_categoria",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, category)
}

// GetAll endpoint para obtener todas las categorías del tenant
// GET /api/categories
func (h *CategoryHandler) GetAll(c *gin.Context) {
	categories, err := h.categoryService.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_obtener_categorias",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"categories": categories})
}

// GetByID endpoint para obtener una categoría específica
// GET /api/categories/:id
func (h *CategoryHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	category, err := h.categoryService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "categoria_no_encontrada",
			Message: "La categoría no existe",
		})
		return
	}

	c.JSON(http.StatusOK, category)
}

// Update endpoint para actualizar una categoría
// PUT /api/categories/:id
func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	var input models.CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	category, err := h.categoryService.Update(c.Request.Context(), id, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_actualizar",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, category)
}

// Delete endpoint para eliminar una categoría
// DELETE /api/categories/:id
func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "id_invalido",
			Message: "El ID proporcionado no es válido",
		})
		return
	}

	if err := h.categoryService.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "error_eliminar",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Categoría eliminada correctamente",
	})
}