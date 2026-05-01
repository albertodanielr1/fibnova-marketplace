package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"fibnova-marketplace/internal/config"
)

// Pool representa el pool de conexiones a PostgreSQL
var Pool *pgxpool.Pool

// Connect establece la conexión con PostgreSQL
// Retorna error si no puede conectar
func Connect(cfg *config.Config) error {
	// Construir URL de conexión
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	// Configuración del pool
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("error al parsear configuración de base de datos: %w", err)
	}

	// Configurar límites del pool
	poolConfig.MaxConns = 25              // Máximo de conexiones simultáneas
	poolConfig.MinConns = 5               // Mínimo de conexiones
	poolConfig.MaxConnLifetime = time.Hour // Tiempo máximo de vida de una conexión
	poolConfig.MaxConnIdleTime = 30 * time.Minute

	// Intentar conectar
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	Pool, err = pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("error al conectar a PostgreSQL: %w", err)
	}

	// Verificar que la conexión funcione
	if err := Pool.Ping(ctx); err != nil {
		return fmt.Errorf("error al verificar conexión: %w", err)
	}

	return nil
}

// Close cierra todas las conexiones del pool
func Close() {
	if Pool != nil {
		Pool.Close()
	}
}

// SetTenant establece el tenant actual para la sesión
// Esto permite que RLS funcione correctamente
func SetTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, "tenant_id", tenantID)
}

// GetTenant obtiene el tenant actual del contexto
func GetTenant(ctx context.Context) string {
	if tenantID, ok := ctx.Value("tenant_id").(string); ok {
		return tenantID
	}
	return ""
}

// WithTenant ejecuta una función con el tenant establecido
func WithTenant(ctx context.Context, tenantID string, fn func(context.Context) error) error {
	return fn(SetTenant(ctx, tenantID))
}