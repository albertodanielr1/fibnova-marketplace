-- =====================================================
-- Marketplace Multitenant - Script PostgreSQL
-- =====================================================

-- -----------------------------------------------------
-- EXTENSIONES NECESARIAS
-- -----------------------------------------------------

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- =====================================================
-- ESTRUCTURA DE TENANTS
-- =====================================================

-- Planos de suscripción (define prioridad en búsquedas)
CREATE TABLE subscription_plans (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    priority_level INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Tenants (tiendas/empresas)
CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    plan_id UUID REFERENCES subscription_plans(id),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- =====================================================
-- PRODUCTOS (Buscador Global)
-- =====================================================

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(12, 2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    search_vector TSVECTOR,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Índice para búsqueda full-text
CREATE INDEX idx_products_search ON products USING GIN(search_vector);

-- Índice compuesto para optimizar búsquedas globales por plan
CREATE INDEX idx_products_tenant_plan ON products(tenant_id, is_active) INCLUDE (name, price);

-- Índice para ordenar por plan de suscripción
CREATE INDEX idx_products_plan_priority ON products(tenant_id, is_active);

-- =====================================================
-- VENTAS (POS - Privadas por tenant)
-- =====================================================

CREATE TABLE sales (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    total_amount DECIMAL(12, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'completed',
    customer_name VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE sale_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sale_id UUID NOT NULL REFERENCES sales(id),
    product_id UUID NOT NULL REFERENCES products(id),
    quantity INT NOT NULL,
    unit_price DECIMAL(12, 2) NOT NULL,
    subtotal DECIMAL(12, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Índices para ventas
CREATE INDEX idx_sales_tenant ON sales(tenant_id, created_at);
CREATE INDEX idx_sale_items_sale ON sale_items(sale_id);
CREATE INDEX idx_sale_items_product ON sale_items(product_id);

-- =====================================================
-- CONFIGURACIÓN RLS (Row Level Security)
-- =====================================================

-- Habilitar RLS en todas las tablas
ALTER TABLE subscription_plans ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE products ENABLE ROW LEVEL SECURITY;
ALTER TABLE sales ENABLE ROW LEVEL SECURITY;
ALTER TABLE sale_items ENABLE ROW LEVEL SECURITY;

-- =====================================================
-- POLÍTICAS RLS
-- =====================================================

-- ----------------------------------------------
-- SUBSCRIPTION_PLANS: Acceso completo (admin)
-- ----------------------------------------------
CREATE POLICY "plans_full_access" ON subscription_plans
    FOR ALL
    USING (true)
    WITH CHECK (true);

-- ----------------------------------------------
-- TENANTS: Acceso propio
-- ----------------------------------------------
CREATE POLICY "tenants_isolation" ON tenants
    FOR ALL
    USING (
        id::text = current_setting('app.current_tenant', true)
    )
    WITH CHECK (
        id::text = current_setting('app.current_tenant', true)
    );

-- ----------------------------------------------
-- PRODUCTS: Lectura pública, escritura privada
-- ----------------------------------------------

-- Lectura: productos activos de cualquier tenant (buscador global)
CREATE POLICY "products_public_read" ON products
    FOR SELECT
    USING (is_active = true);

-- Escritura: solo productos del tenant activo
CREATE POLICY "products_tenant_isolation" ON products
    FOR ALL
    USING (
        tenant_id::text = current_setting('app.current_tenant', true)
    )
    WITH CHECK (
        tenant_id::text = current_setting('app.current_tenant', true)
    );

-- ----------------------------------------------
-- SALES: Totalmente privadas por tenant
-- ----------------------------------------------
CREATE POLICY "sales_tenant_isolation" ON sales
    FOR ALL
    USING (
        tenant_id::text = current_setting('app.current_tenant', true)
    )
    WITH CHECK (
        tenant_id::text = current_setting('app.current_tenant', true)
    );

-- ----------------------------------------------
-- SALE_ITEMS: Privadas por tenant (a través de sales)
-- ----------------------------------------------
CREATE POLICY "sale_items_tenant_isolation" ON sale_items
    FOR ALL
    USING (
        sale_id IN (
            SELECT id FROM sales
            WHERE tenant_id::text = current_setting('app.current_tenant', true)
        )
    )
    WITH CHECK (
        sale_id IN (
            SELECT id FROM sales
            WHERE tenant_id::text = current_setting('app.current_tenant', true)
        )
    );

-- =====================================================
-- FUNCIÓN PARA ACTUALIZAR SEARCH_VECTOR
-- =====================================================

CREATE OR REPLACE FUNCTION products_search_trigger()
RETURNS TRIGGER AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('spanish', COALESCE(NEW.name, '')), 'A') ||
        setweight(to_tsvector('spanish', COALESCE(NEW.description, '')), 'B');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER products_search_update
    BEFORE INSERT OR UPDATE ON products
    FOR EACH ROW
    EXECUTE FUNCTION products_search_trigger();

-- =====================================================
-- FUNCIÓN PARA BUSQUEDA GLOBAL ( estilo Mercado Libre)
-- =====================================================

CREATE OR REPLACE FUNCTION search_products(p_query TEXT, p_limit INT DEFAULT 20)
RETURNS TABLE (
    id UUID,
    tenant_id UUID,
    name VARCHAR(255),
    description TEXT,
    price DECIMAL,
    tenant_name VARCHAR(255),
    plan_priority INT,
    rank REAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        p.id,
        p.tenant_id,
        p.name::VARCHAR(255),
        p.description,
        p.price,
        t.name::VARCHAR(255) AS tenant_name,
        sp.priority_level AS plan_priority,
        ts_rank(p.search_vector, plainto_tsquery('spanish', p_query)) AS rank
    FROM products p
    JOIN tenants t ON p.tenant_id = t.id
    JOIN subscription_plans sp ON t.plan_id = sp.id
    WHERE
        p.is_active = true
        AND p.search_vector @@ plainto_tsquery('spanish', p_query)
    ORDER BY
        sp.priority_level DESC,
        rank DESC
    LIMIT p_limit;
END;
$$ LANGUAGE plpgsql;

-- =====================================================
-- DATOS DE EJEMPLO
-- =====================================================

-- Planos de suscripción
INSERT INTO subscription_plans (name, priority_level) VALUES
    ('Free', 1),
    ('Basic', 2),
    ('Premium', 3),
    ('Enterprise', 4);

-- Tenants de ejemplo
INSERT INTO tenants (name, slug, plan_id) VALUES
    ('Tienda Tech', 'tienda-tech', (SELECT id FROM subscription_plans WHERE name = 'Premium')),
    ('Fashion Store', 'fashion-store', (SELECT id FROM subscription_plans WHERE name = 'Basic')),
    ('Supermercado Local', 'supermercado-local', (SELECT id FROM subscription_plans WHERE name = 'Free'));

-- Productos de ejemplo
INSERT INTO products (tenant_id, name, description, price, stock) VALUES
    ((SELECT id FROM tenants WHERE slug = 'tienda-tech'), 'Laptop Pro 15', 'Laptop de alta gama para desarrolladores', 1500.00, 10),
    ((SELECT id FROM tenants WHERE slug = 'tienda-tech'), 'Mouse Inalámbrico', 'Mouse ergonómico wireless', 25.99, 50),
    ((SELECT id FROM tenants WHERE slug = 'fashion-store'), 'Camisa Formal', 'Camisa de algodón para oficina', 45.00, 100),
    ((SELECT id FROM tenants WHERE slug = 'supermercado-local'), 'Arroz 1kg', 'Arroz premium tipo extra', 2.50, 500);

-- =====================================================
-- USUARIOS POR TENANT (Admin, Staff, Vendedores)
-- =====================================================

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'staff',
    is_active BOOLEAN DEFAULT TRUE,
    last_login TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_tenant ON users(tenant_id);
CREATE INDEX idx_users_email ON users(email);

-- =====================================================
-- CATEGORÍAS DE PRODUCTOS (por tenant)
-- =====================================================

CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    parent_id UUID REFERENCES categories(id),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_categories_tenant ON categories(tenant_id);
CREATE INDEX idx_categories_parent ON categories(parent_id);

-- =====================================================
-- CLIENTES (para POS y ventas online)
-- =====================================================

CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    email VARCHAR(255),
    phone VARCHAR(50),
    full_name VARCHAR(255) NOT NULL,
    address TEXT,
    document_type VARCHAR(20),
    document_number VARCHAR(50),
    customer_type VARCHAR(20) DEFAULT 'regular',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_customers_tenant ON customers(tenant_id);

-- =====================================================
-- PEDIDOS ONLINE (E-commerce)
-- =====================================================

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    customer_id UUID REFERENCES customers(id),
    order_number VARCHAR(50) NOT NULL UNIQUE,
    status VARCHAR(50) DEFAULT 'pending',
    subtotal DECIMAL(12, 2) NOT NULL,
    tax_amount DECIMAL(12, 2) DEFAULT 0,
    shipping_amount DECIMAL(12, 2) DEFAULT 0,
    total_amount DECIMAL(12, 2) NOT NULL,
    payment_method VARCHAR(50),
    payment_status VARCHAR(50) DEFAULT 'pending',
    shipping_address TEXT,
    notes TEXT,
    ordered_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_orders_tenant ON orders(tenant_id, status);
CREATE INDEX idx_orders_customer ON orders(customer_id);

CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id),
    product_id UUID NOT NULL REFERENCES products(id),
    quantity INT NOT NULL,
    unit_price DECIMAL(12, 2) NOT NULL,
    subtotal DECIMAL(12, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_order_items_order ON order_items(order_id);
CREATE INDEX idx_order_items_product ON order_items(product_id);

-- =====================================================
-- INVENTARIO (Movimientos de stock)
-- =====================================================

CREATE TABLE inventory_movements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    product_id UUID NOT NULL REFERENCES products(id),
    movement_type VARCHAR(20) NOT NULL,
    quantity INT NOT NULL,
    reference_type VARCHAR(50),
    reference_id UUID,
    notes TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_inventory_tenant_product ON inventory_movements(tenant_id, product_id, created_at);

-- =====================================================
-- IMÁGENES DE PRODUCTOS
-- =====================================================

CREATE TABLE product_images (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    url VARCHAR(500) NOT NULL,
    is_primary BOOLEAN DEFAULT FALSE,
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_product_images_product ON product_images(product_id);

-- =====================================================
-- RESEÑAS/REVIEWS
-- =====================================================

CREATE TABLE reviews (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    customer_id UUID REFERENCES customers(id),
    rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment TEXT,
    is_approved BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_reviews_product ON reviews(product_id, is_approved);

-- =====================================================
-- PAGOS (Métodos de pago por venta)
-- =====================================================

CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    sale_id UUID REFERENCES sales(id),
    order_id UUID REFERENCES orders(id),
    payment_method VARCHAR(50) NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    reference VARCHAR(255),
    status VARCHAR(50) DEFAULT 'completed',
    paid_at TIMESTAMP DEFAULT NOW(),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_payments_tenant ON payments(tenant_id, created_at);

-- =====================================================
-- SUSCRIPCIONES DE TENANTS (Estado de plan)
-- =====================================================

CREATE TABLE tenant_subscriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    plan_id UUID NOT NULL REFERENCES subscription_plans(id),
    start_date DATE NOT NULL,
    end_date DATE,
    is_active BOOLEAN DEFAULT TRUE,
    auto_renew BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_tenant_subscriptions_tenant ON tenant_subscriptions(tenant_id, is_active);

-- =====================================================
-- RLS PARA NUEVAS TABLAS
-- =====================================================

ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE customers ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE inventory_movements ENABLE ROW LEVEL SECURITY;
ALTER TABLE product_images ENABLE ROW LEVEL SECURITY;
ALTER TABLE reviews ENABLE ROW LEVEL SECURITY;
ALTER TABLE payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_subscriptions ENABLE ROW LEVEL SECURITY;

-- Políticas RLS para nuevas tablas
CREATE POLICY "users_tenant_isolation" ON users
    FOR ALL
    USING (tenant_id::text = current_setting('app.current_tenant', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant', true));

CREATE POLICY "categories_tenant_isolation" ON categories
    FOR ALL
    USING (tenant_id::text = current_setting('app.current_tenant', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant', true));

CREATE POLICY "customers_tenant_isolation" ON customers
    FOR ALL
    USING (tenant_id::text = current_setting('app.current_tenant', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant', true));

CREATE POLICY "orders_tenant_isolation" ON orders
    FOR ALL
    USING (tenant_id::text = current_setting('app.current_tenant', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant', true));

CREATE POLICY "order_items_tenant_isolation" ON order_items
    FOR ALL
    USING (order_id IN (SELECT id FROM orders WHERE tenant_id::text = current_setting('app.current_tenant', true)))
    WITH CHECK (order_id IN (SELECT id FROM orders WHERE tenant_id::text = current_setting('app.current_tenant', true)));

CREATE POLICY "inventory_tenant_isolation" ON inventory_movements
    FOR ALL
    USING (tenant_id::text = current_setting('app.current_tenant', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant', true));

CREATE POLICY "product_images_isolation" ON product_images
    FOR ALL
    USING (product_id IN (SELECT id FROM products WHERE tenant_id::text = current_setting('app.current_tenant', true)))
    WITH CHECK (product_id IN (SELECT id FROM products WHERE tenant_id::text = current_setting('app.current_tenant', true)));

CREATE POLICY "reviews_product_read" ON reviews
    FOR SELECT
    USING (is_approved = true);

CREATE POLICY "reviews_tenant_isolation" ON reviews
    FOR ALL
    USING (product_id IN (SELECT id FROM products WHERE tenant_id::text = current_setting('app.current_tenant', true)))
    WITH CHECK (product_id IN (SELECT id FROM products WHERE tenant_id::text = current_setting('app.current_tenant', true)));

CREATE POLICY "payments_tenant_isolation" ON payments
    FOR ALL
    USING (tenant_id::text = current_setting('app.current_tenant', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant', true));

CREATE POLICY "tenant_subscriptions_isolation" ON tenant_subscriptions
    FOR ALL
    USING (tenant_id::text = current_setting('app.current_tenant', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant', true));

-- =====================================================
-- ACTUALIZAR PRODUCTS PARA TENER CATEGORY
-- =====================================================

ALTER TABLE products ADD COLUMN category_id UUID REFERENCES categories(id);
CREATE INDEX idx_products_category ON products(category_id);

-- =====================================================
-- VISTAS ÚTILES
-- =====================================================

-- Vista: Productos con imagen principal
CREATE OR REPLACE VIEW products_with_image AS
SELECT
    p.*,
    pi.url as primary_image
FROM products p
LEFT JOIN (
    SELECT product_id, url
    FROM product_images
    WHERE is_primary = true
) pi ON p.id = pi.product_id;

-- Vista: Resumen de ventas por tenant
CREATE OR REPLACE VIEW sales_summary AS
SELECT
    tenant_id,
    COUNT(*) as total_orders,
    SUM(total_amount) as total_revenue,
    MAX(created_at) as last_sale
FROM sales
GROUP BY tenant_id;

-- =====================================================
-- USO: Configurar tenant activo para una sesión
-- =====================================================
-- SET app.current_tenant = 'uuid-del-tenant';
-- SELECT * FROM products; -- Solo verá productos de ese tenant
-- SELECT * FROM search_products('laptop'); -- Buscador global ordenado por plan