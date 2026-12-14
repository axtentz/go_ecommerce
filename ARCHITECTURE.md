# ARCHITECTURE.md — `github.com/axtentz/go_ecommerce`

## 1. Diagrama de Arquitectura (ASCII)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        CLIENTE (Browser / curl)                         │
└──────────────────────────────┬────────────────────────────────────────┘
                               │ HTTP
                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  PRESENTATION LAYER (Chi v5 Router + Go html/template)                  │
│  ┌───────────────────────────────────────────────────────────────────┐  │
│  │  Web: /, /products, /products/{id}, /cart, /login, /register,     │  │
│  │       /admin                                                      │  │
│  │  API: /api/v1/{auth,categories,products,cart,orders,payments,     │  │
│  │       admin}                                                      │  │
│  │  Templates: web/templates/*.html | Static: web/static/{css,js}    │  │
│  └───────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────┬────────────────────────────────────────┘
                               │ Handler → Service
                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  BUSINESS LOGIC LAYER (internal/*)                                      │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐      │
│  │  Auth    │ │ Products │ │   Cart   │ │  Orders  │ │ Payments │      │
│  │ Service  │ │ Service  │ │ Service  │ │ Service  │ │ Service  │      │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘      │
│  ┌──────────┐                                                           │
│  │  Admin   │                                                           │
│  │ Service  │                                                           │
│  └──────────┘                                                           │
└──────────────────────────────┬────────────────────────────────────────┘
                               │ Repository / database/sql
                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  DATA ACCESS LAYER (pkg/database + migrations/*.sql)                    │
│  ┌───────────────────────────────────────────────────────────────────┐  │
│  │  SQLite (modernc.org/sqlite, pure Go, zero CGO)                   │  │
│  │  Auto-migrations on startup: 001_init.sql, 002_indexes.sql        │  │
│  └───────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────┘
```

**Flujo de una petición HTTP:**
`HTTP Request → Chi v5 (logging, cors, rate_limit, auth) → Handler → Service → Repository (database/sql) → SQLite → JSON / HTML`

---

## 2. Estructura de Directorios (Única Fuente de Verdad)

```
go_project1/
├── cmd/
│   └── server/
│       └── main.go
├── pkg/
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   ├── db.go
│   │   ├── migrations.go
│   │   └── transaction.go
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── cors.go
│   │   ├── rate_limit.go
│   │   └── logging.go
│   └── utils/
│       ├── jwt.go
│       ├── password.go
│       ├── validator.go
│       ├── errors.go
│       └── response.go
├── internal/
│   ├── auth/
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── service.go
│   │   ├── handler.go
│   │   └── auth_test.go
│   ├── products/
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── service.go
│   │   ├── handler.go
│   │   └── products_test.go
│   ├── cart/
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── service.go
│   │   ├── handler.go
│   │   └── cart_test.go
│   ├── orders/
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── service.go
│   │   ├── handler.go
│   │   └── orders_test.go
│   ├── payments/
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── service.go
│   │   ├── handler.go
│   │   ├── stripe_mock.go
│   │   └── payments_test.go
│   └── admin/
│       ├── model.go
│       ├── repository.go
│       ├── service.go
│       ├── handler.go
│       └── admin_test.go
├── web/
│   ├── templates/
│   │   ├── base.html
│   │   ├── home.html
│   │   ├── products.html
│   │   ├── product_detail.html
│   │   ├── cart.html
│   │   ├── login.html
│   │   ├── register.html
│   │   └── admin/
│   │       └── dashboard.html
│   └── static/
│       ├── css/
│       │   └── app.css
│       ├── js/
│       │   ├── app.js
│       │   └── auth.js
│       └── images/
├── migrations/
│   ├── 001_init.sql
│   └── 002_indexes.sql
├── tests/
│   ├── integration_test.go
│   └── curl_tests.sh
├── .env.example
├── .gitignore
├── Makefile
├── go.mod
├── ARCHITECTURE.md
├── IMPLEMENTATION_PLAN.md
└── README.md
```

---

## 3. Contratos Exactos de Go (Guía Anti-Alucinación)

> **Regla:** Los subagentes deben usar exactamente estas firmas e imports de las 5 dependencias permitidas (`chi/v5`, `jwt/v5`, `x/crypto`, `godotenv`, `modernc.org/sqlite`).

### 3.1 `chi/v5` URL Params
```go
import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func parseIDParam(r *http.Request, key string) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, key), 10, 64)
}
```

### 3.2 `golang-jwt/jwt/v5` (HS256 + `iss` + `aud`)
```go
import (
	"fmt"
	"github.com/golang-jwt/jwt/v5"
)

func ParseAccessToken(tokenStr, secret, issuer, audience string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(t *jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
	)
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token: %w", err)
	}
	return claims, nil
}
```

### 3.3 `database/sql` + `modernc.org/sqlite` + `WithTx`
```go
package database

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
)

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;`); err != nil {
		return nil, err
	}
	return db, db.Ping()
}

func WithTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
```

### 3.4 `pkg/utils/response.go`
```go
package utils

import (
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}
```

---

## 4. Módulos y Endpoints API REST (`/api/v1/...`)

| Módulo | Responsabilidad | Endpoints |
|--------|----------------|-----------|
| **Auth** | Registro, login, refresh, logout | `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout` |
| **Products** | Productos y categorías | `GET /api/v1/categories`, `POST /api/v1/categories` (admin), `GET /api/v1/products`, `GET /api/v1/products/{id}`, `POST /api/v1/products` (admin), `PUT /api/v1/products/{id}` (admin), `DELETE /api/v1/products/{id}` (admin) |
| **Cart** | Carrito persistente en SQLite | `GET /api/v1/cart`, `POST /api/v1/cart/items`, `PUT /api/v1/cart/items/{id}`, `DELETE /api/v1/cart/items/{id}`, `DELETE /api/v1/cart` |
| **Orders** | Pedidos y máquina de estados | `POST /api/v1/orders`, `GET /api/v1/orders`, `GET /api/v1/orders/{id}`, `POST /api/v1/orders/{id}/cancel`, `PUT /api/v1/orders/{id}/status` (admin) |
| **Payments** | `StripeMock` + webhook HMAC | `POST /api/v1/payments/checkout`, `GET /api/v1/payments/{id}`, `POST /api/v1/payments/webhook`, `POST /api/v1/payments/{id}/refund` (admin) |
| **Admin** | Dashboard, usuarios, órdenes | `GET /api/v1/admin/dashboard`, `GET /api/v1/admin/users`, `PUT /api/v1/admin/users/{id}/role`, `DELETE /api/v1/admin/users/{id}`, `GET /api/v1/admin/orders` |
| **Web HTML** | Vistas server-side | `GET /`, `GET /products`, `GET /products/{id}`, `GET /cart`, `GET /login`, `GET /register`, `GET /admin` |

---

## 5. Esquema SQLite y Diagrama ERD

- Todas las llaves primarias usan `INTEGER PRIMARY KEY AUTOINCREMENT` (`int64` en Go).
- Tablas en `migrations/001_init.sql`: `users` (`role TEXT NOT NULL DEFAULT 'user' CHECK(role IN ('user','admin'))`, `active INTEGER NOT NULL DEFAULT 1`), `refresh_tokens`, `categories`, `products`, `cart_items`, `orders`, `order_items`, `payments`, `audit_logs`.
- Índices en `migrations/002_indexes.sql`.
- Búsqueda case-insensitive: `LOWER(name) LIKE LOWER(?)`.

```
USERS ||--o{ REFRESH_TOKENS : owns
USERS ||--o{ ORDERS : places
USERS ||--o{ CART_ITEMS : owns
USERS ||--o{ AUDIT_LOGS : performs
CATEGORIES ||--o{ PRODUCTS : contains
PRODUCTS ||--o{ ORDER_ITEMS : has
PRODUCTS ||--o{ CART_ITEMS : in_cart
ORDERS ||--o{ ORDER_ITEMS : contains
ORDERS ||--o{ PAYMENTS : has
```

---

## 6. Decisiones Arquitectónicas (ADRs)

### ADR-001: Monolito Modular (`internal/*`)
Aplicación monolítica con paquetes `internal/` separados por dominio. Evita complejidad operativa de microservicios manteniendo encapsulación clara.

### ADR-002: Chi v5 (`github.com/go-chi/chi/v5`)
Router minimalista, compatible con `net/http` estándar, con parámetros `{id}` vía `chi.URLParam(r, "id")`.

### ADR-003: SQLite (`modernc.org/sqlite`) sobre `database/sql`
Driver puro en Go (cero CGO) como único motor implementado. El uso de `database/sql` estándar permite sustituirlo en el futuro por PostgreSQL en producción sin cambiar la lógica de negocio.

### ADR-004: Templates HTML (`html/template`)
Renderizado server-side en `web/templates/` con Tailwind CSS (CDN) y JavaScript vanilla en `web/static/js/`.

### ADR-005: JWT HS256 + Refresh Tokens en SQLite
Access Token (15 min) + Refresh Token (7 días, almacenado con hash en `refresh_tokens`). Sin dependencias externas de caché.

---

## Interfaces, Polimorfismo (POO) y 8 Servicios Web (Estado Actual)

- **Interfaces y Polimorfismo:**
  - `PasarelaPago` (`internal/payments/pasarela.go`) con dos implementaciones intercambiables: `PasarelaTarjeta` (`card_...`, firma HMAC-SHA256) y `PasarelaTransferencia` (`bank_...`).
  - Interfaces de repositorio (`RepositorioAuth`, `RepositorioProductos`, `RepositorioCarrito`, `RepositorioOrdenes`, `RepositorioPagos`, `RepositorioAdmin`) definidas en cada servicio.
  - `CatalogoLectura` (`cmd/server/web.go`) desacoplando la capa web de `products.Repositorio`.
- **8 Servicios Web REST (JSON):**
  1. `GET /health` (estado del servidor y `PingContext` a SQLite)
  2. `/api/v1/auth/{register,login,refresh,logout,me}`
  3. `/api/v1/categories`
  4. `/api/v1/products` (búsqueda en nombre y descripción + paginación)
  5. `/api/v1/cart` y `/api/v1/cart/items`
  6. `/api/v1/orders` (creación atómica, cancelación con reposición de stock y cambio de estado)
  7. `/api/v1/payments/{checkout,{id},webhook,{id}/refund}`
  8. `/api/v1/admin/{dashboard,users,orders}` + vista web `GET /admin`
