package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"fibnova-marketplace/internal/models"
	"fibnova-marketplace/internal/services"
)

// AuthHandler maneja los endpoints de autenticación
type AuthHandler struct {
	authService *services.AuthService
}

// NewAuthHandler crea un nuevo handler de autenticación
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login endpoint para iniciar sesión
// POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var input models.LoginInput

	// Bind y validación del request
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	// Llamar al servicio
	response, err := h.authService.Login(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error:   "error_login",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Register endpoint para registrar un nuevo usuario
// POST /api/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var input models.UserInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_validacion",
			Message: err.Error(),
		})
		return
	}

	// Obtener tenant del contexto (del JWT)
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error",
			Message: "tenant no identificado",
		})
		return
	}

	response, err := h.authService.Register(c.Request.Context(), input, tenantID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "error_registro",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// Me endpoint para obtener el usuario actual
// GET /api/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error: "no_autenticado",
		})
		return
	}

	// Aquí podríamos buscar más datos del usuario si es necesario
	c.JSON(http.StatusOK, gin.H{
		"user_id":   userID,
		"tenant_id": c.GetString("tenant_id"),
		"email":     c.GetString("email"),
		"role":      c.GetString("role"),
	})
}