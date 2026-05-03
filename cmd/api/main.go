package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"fibnova-marketplace/internal/config"
	"fibnova-marketplace/internal/database"
	"fibnova-marketplace/internal/handlers"
	"fibnova-marketplace/internal/middleware"
	"fibnova-marketplace/internal/services"
)

func main() {
	// Cargar configuración desde variables de entorno
	cfg := config.Load()

	// Conectar a PostgreSQL
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	defer database.Close()

	log.Println("Conexión a PostgreSQL establecida")

	// Inicializar servicios
	authService := services.NewAuthService(cfg)
	productService := services.NewProductService()
	tenantService := services.NewTenantService()
	categoryService := services.NewCategoryService()
	saleService := services.NewSaleService()

	// Inicializar handlers
	authHandler := handlers.NewAuthHandler(authService)
	productHandler := handlers.NewProductHandler(productService)
	tenantHandler := handlers.NewTenantHandler(tenantService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	saleHandler := handlers.NewSaleHandler(saleService)

	// Configurar Gin
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Middleware de seguridad global
	router.Use(middleware.SecurityHeaders())

	// Configurar CORS
	router.Use(middleware.CORSMiddleware("*"))

	// Rate limiting global
	router.Use(middleware.RateLimiter(cfg.RateLimitRequests, cfg.RateLimitSeconds))

	// Rutas públicas
	public := router.Group("/api/public")
	{
		// Buscador global (sin auth requerida)
		public.GET("/products/search", productHandler.SearchGlobal)
	}

	// Rutas de autenticación (sin auth requerida para login)
	auth := router.Group("/api/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
	}

	// Rutas protegidas (requieren JWT)
	protected := router.Group("/api")
	protected.Use(middleware.Auth(cfg))
	{
		// Auth
		protected.GET("/auth/me", authHandler.Me)

		// Productos - todos los roles pueden acceder
		products := protected.Group("/products")
		{
			products.GET("", productHandler.GetAll)
			products.GET("/with-images", productHandler.GetWithImages)
			products.GET("/:id", productHandler.GetByID)
			
			// Solo admin y staff pueden crear/actualizar/eliminar
			products.POST("", middleware.RequireRole("admin", "staff"), productHandler.Create)
			products.PUT("/:id", middleware.RequireRole("admin", "staff"), productHandler.Update)
			products.DELETE("/:id", middleware.RequireRole("admin", "staff"), productHandler.Delete)
		}

		// Categorías
		categories := protected.Group("/categories")
		{
			categories.GET("", categoryHandler.GetAll)
			categories.GET("/:id", categoryHandler.GetByID)
			categories.POST("", middleware.RequireRole("admin", "staff"), categoryHandler.Create)
			categories.PUT("/:id", middleware.RequireRole("admin", "staff"), categoryHandler.Update)
			categories.DELETE("/:id", middleware.RequireRole("admin", "staff"), categoryHandler.Delete)
		}

		// Tenants
		tenants := protected.Group("/tenants")
		{
			tenants.GET("", tenantHandler.GetAll)
			tenants.GET("/:id", tenantHandler.GetByID)
			tenants.POST("", middleware.RequireRole("admin"), tenantHandler.Create)
			tenants.PUT("/:id", middleware.RequireRole("admin"), tenantHandler.Update)
		}

		// Ventas (POS)
		sales := protected.Group("/sales")
		{
			sales.GET("", saleHandler.GetAll)
			sales.GET("/:id", saleHandler.GetByID)
			sales.POST("", saleHandler.Create)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Iniciar servidor
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Servidor iniciando en http://localhost%s", addr)
	log.Printf("Ambiente: %s", cfg.Environment)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}