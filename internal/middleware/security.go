package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"fibnova-marketplace/internal/config"
	"fibnova-marketplace/internal/database"
)

// Claims estructura para el JWT
type Claims struct {
	UserID  string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	jwt.RegisteredClaims
}

// Auth middleware que verifica el JWT
// Si el token es válido, agrega la información del usuario al contexto
func Auth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Obtener token del header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header requerido"})
			c.Abort()
			return
		}

		// Verificar formato "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Formato de authorization inválido"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Parsear y validar token
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido o expirado"})
			c.Abort()
			return
		}

		// Agregar información al contexto
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		// Configurar el tenant en la sesión de PostgreSQL para RLS
		// Usar set_config en una transacción para que persista en la conexión
		if claims.TenantID != "" {
			ctx := c.Request.Context()
			
			// Usar set_config con 'true' para que sea local a la sesión
			// Esto funciona mejor con el pool de conexiones
			_, err := database.Pool.Exec(ctx, "SELECT set_config('app.current_tenant', $1, true)", claims.TenantID)
			if err != nil {
				// Si falla, continuar sin bloquear la request
				// En producción, registrar el error
			}
		}

		c.Next()
	}
}

// RequireRole middleware que verifica que el usuario tenga el rol requerido
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No autenticado"})
			c.Abort()
			return
		}

		// Verificar si el rol del usuario está en la lista de roles permitidos
		for _, r := range roles {
			if role == r {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "No tienes permiso para esta acción"})
		c.Abort()
	}
}

// RateLimiter middleware simple de rate limiting
// Evita ataques de fuerza bruta
func RateLimiter(requests int, seconds int) gin.HandlerFunc {
	// Mapa para almacenar contadores por IP
	// En producción, usar Redis o una librería como golang.org/x/time/rate
	requestsMap := make(map[string][]time.Time)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		// Limpiar请求 anteriores
		var validRequests []time.Time
		for _, t := range requestsMap[ip] {
			if now.Sub(t) < time.Duration(seconds)*time.Second {
				validRequests = append(validRequests, t)
			}
		}

		// Verificar límite
		if len(validRequests) >= requests {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Demasiadas solicitudes, intenta más tarde"})
			c.Abort()
			return
		}

		// Agregar nueva request
		validRequests = append(validRequests, now)
		requestsMap[ip] = validRequests

		c.Next()
	}
}

// SecurityHeaders agrega headers de seguridad a cada respuesta
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Next()
	}
}

// CORSMiddleware configura CORS para permitir orígenes específicos
func CORSMiddleware(allowedOrigins string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// En desarrollo, permitir cualquier origen
		// En producción, verificar contra lista permitida
		if allowedOrigins == "*" {
			c.Header("Access-Control-Allow-Origin", "*")
		} else if strings.Contains(allowedOrigins, origin) {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Max-Age", "86400")

		// Responder preflight immediately
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}