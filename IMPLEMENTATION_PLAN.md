# IMPLEMENTATION PLAN — `github.com/axtentz/go_ecommerce`

> **Stack:** Go 1.26+ | **DB:** SQLite (`modernc.org/sqlite` + `database/sql`) | **Router:** `chi/v5` | **Frontend:** `html/template` + Tailwind CSS (CDN) + JS vanilla

---

## Protocolo para Harness `opened-ai` (TI Manager + Subagentes de Modelos Pequeños)

1. **Delegación atómica:** Cada tarea para `semi_sr_dev` debe tocar **1 a 3 archivos máximo**.
2. **Brief compacto:** El `task_brief` debe tener **menos de 150 palabras**, indicando rutas exactas, firmas esperadas y criterios de aceptación.
3. **Gate obligatorio (`qa_tester`):** Después de cada fase o bloque, ejecutar:
   ```bash
   go build ./... && go vet ./... && go test -v ./<pkg>/...
   ```
4. **Cero dependencias extra:** Solo se permiten las 5 librerías de `go.mod`: `github.com/go-chi/chi/v5`, `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto`, `github.com/joho/godotenv`, `modernc.org/sqlite`.

---

## Fase 0: Preparación del Entorno
**Objetivo:** Inicializar módulo Go, configuración `.env` y estructura base.

| Archivo | Acción |
|---------|--------|
| `go.mod` | `go mod init github.com/axtentz/go_ecommerce` con las 5 dependencias |
| `.env.example` | `DB_PATH=./data/ecommerce.db`, `JWT_SECRET=...`, `PORT=8080`, `ADMIN_EMAIL=...` |
| `pkg/config/config.go` | Carga `.env` con `godotenv` y struct `Config` tipada |
| `cmd/server/main.go` | Entry point mínimo con `flag` / `http.Server` |
| `Makefile` | Targets: `run`, `test`, `build`, `vet` |
| `.gitignore` | `.env`, `data/`, `*.db`, `bin/` |

**Verificación:**
- [ ] `go mod tidy && go build ./... && go vet ./...`

---

## Fase 1: Capa de Datos y Utilidades
**Objetivo:** SQLite, migraciones automáticas, transacciones y utilidades base.

| Archivo | Acción |
|---------|--------|
| `migrations/001_init.sql` | Tablas: `users` (`role TEXT NOT NULL DEFAULT 'user' CHECK(role IN ('user','admin'))`, `active INTEGER NOT NULL DEFAULT 1`), `refresh_tokens`, `categories`, `products`, `cart_items`, `orders`, `order_items`, `payments`, `audit_logs` |
| `migrations/002_indexes.sql` | Índices en FKs y columnas de búsqueda |
| `pkg/database/db.go` | `Open(dsn)` con `modernc.org/sqlite` + `PRAGMA foreign_keys = ON` |
| `pkg/database/migrations.go` | Ejecuta `001_init.sql` y `002_indexes.sql` al iniciar |
| `pkg/database/transaction.go` | `WithTx(ctx, db, fn)` |
| `pkg/utils/jwt.go` | HS256, `WithValidMethods([]string{"HS256"})`, `iss`, `aud`, `exp` |
| `pkg/utils/password.go` | `bcrypt` cost 12 |
| `pkg/utils/validator.go` | Validación de email, precio, stock |
| `pkg/utils/errors.go` | Errores de dominio con `errors.Is` |
| `pkg/utils/response.go` | `WriteJSON` y `WriteError` |

**Verificación:**
- [ ] `go test -v ./pkg/...`

---

## Fase 2: Módulo Auth y Middlewares
**Objetivo:** Registro, login, refresh, logout y middlewares globales.

| Archivo | Acción |
|---------|--------|
| `pkg/middleware/auth.go` | `AuthRequired`, `AdminRequired` |
| `pkg/middleware/cors.go` | Headers CORS |
| `pkg/middleware/rate_limit.go` | Rate limiter en memoria |
| `pkg/middleware/logging.go` | Logging de peticiones HTTP |
| `internal/auth/model.go` | `User`, `RegisterRequest`, `LoginRequest`, `TokenResponse` |
| `internal/auth/repository.go` | CRUD `users` y `refresh_tokens` |
| `internal/auth/service.go` | `Register`, `Login`, `Refresh`, `Logout` |
| `internal/auth/handler.go` | `POST /api/v1/auth/register`, `login`, `refresh`, `logout` |
| `internal/auth/auth_test.go` | Tests unitarios |

**Verificación:**
- [ ] `go build ./... && go vet ./... && go test -v ./internal/auth/...`

---

## Fase 3: Módulo Products (Productos + Categorías)
**Objetivo:** CRUD de categorías y productos, búsqueda y paginación.

| Archivo | Acción |
|---------|--------|
| `internal/products/model.go` | `Category`, `Product`, `ProductFilter`, `ProductPage` |
| `internal/products/repository.go` | Queries SQLite (`LOWER(name) LIKE LOWER(?)`, `LIMIT/OFFSET`) |
| `internal/products/service.go` | Validación de precio/stock y lógica de negocio |
| `internal/products/handler.go` | `GET/POST /api/v1/categories`, `GET/POST/PUT/DELETE /api/v1/products/{id}` |
| `internal/products/products_test.go` | Tests unitarios |

**Verificación:**
- [ ] `go build ./... && go vet ./... && go test -v ./internal/products/...`

---

## Fase 4: Módulo Cart
**Objetivo:** Carrito persistente en SQLite (`cart_items`) para usuarios autenticados.

| Archivo | Acción |
|---------|--------|
| `internal/cart/model.go` | `CartItem`, `Cart`, `AddItemRequest`, `UpdateItemRequest` |
| `internal/cart/repository.go` | Persistencia en tabla `cart_items` |
| `internal/cart/service.go` | `GetCart`, `AddItem`, `UpdateQuantity`, `RemoveItem`, `Clear` |
| `internal/cart/handler.go` | `GET /api/v1/cart`, `POST /api/v1/cart/items`, `PUT/DELETE /api/v1/cart/items/{id}`, `DELETE /api/v1/cart` |
| `internal/cart/cart_test.go` | Tests unitarios |

**Verificación:**
- [ ] `go build ./... && go vet ./... && go test -v ./internal/cart/...`

---

## Fase 5: Módulo Orders
**Objetivo:** Creación atómica de pedidos desde el carrito y máquina de estados.

| Archivo | Acción |
|---------|--------|
| `internal/orders/model.go` | `Order`, `OrderItem`, `OrderStatus` |
| `internal/orders/repository.go` | Queries transaccionales (`WithTx`) |
| `internal/orders/service.go` | `CreateOrder` (descuenta stock), `GetOrders`, `CancelOrder`, `UpdateStatus` |
| `internal/orders/handler.go` | `POST/GET /api/v1/orders`, `GET /api/v1/orders/{id}`, `POST /api/v1/orders/{id}/cancel`, `PUT /api/v1/orders/{id}/status` |
| `internal/orders/orders_test.go` | Tests unitarios |

**Verificación:**
- [ ] `go build ./... && go vet ./... && go test -v ./internal/orders/...`

---

## Fase 6: Módulo Payments
**Objetivo:** Simulador `StripeMock` en Go puro + webhook HMAC-SHA256 idempotente.

| Archivo | Acción |
|---------|--------|
| `internal/payments/model.go` | `Payment`, `CheckoutRequest`, `WebhookEvent` |
| `internal/payments/stripe_mock.go` | Simulador puro en Go + firma HMAC (`crypto/hmac`, `crypto/sha256`) |
| `internal/payments/repository.go` | Persistencia `payments` e idempotencia por `event_id` |
| `internal/payments/service.go` | `Checkout`, `GetPayment`, `HandleWebhook`, `Refund` |
| `internal/payments/handler.go` | `POST /api/v1/payments/checkout`, `GET /api/v1/payments/{id}`, `POST /api/v1/payments/webhook`, `POST /api/v1/payments/{id}/refund` |
| `internal/payments/payments_test.go` | Tests unitarios |

**Verificación:**
- [ ] `go build ./... && go vet ./... && go test -v ./internal/payments/...`

---

## Fase 7: Módulo Admin
**Objetivo:** Panel administrativo para métricas, usuarios y órdenes.

| Archivo | Acción |
|---------|--------|
| `internal/admin/model.go` | `DashboardStats`, `UserSummary`, `OrderSummary` |
| `internal/admin/repository.go` | Agregaciones SQLite y listado paginado |
| `internal/admin/service.go` | `GetDashboard`, `ListUsers`, `UpdateUserRole`, `SoftDeleteUser`, `ListOrders` |
| `internal/admin/handler.go` | `GET /api/v1/admin/dashboard`, `GET /api/v1/admin/users`, `PUT /api/v1/admin/users/{id}/role`, `DELETE /api/v1/admin/users/{id}`, `GET /api/v1/admin/orders` |
| `internal/admin/admin_test.go` | Tests unitarios |

**Verificación:**
- [ ] `go build ./... && go vet ./... && go test -v ./internal/admin/...`

---

## Fase 8: Frontend (`web/templates` y `web/static`)
**Objetivo:** Vistas HTML server-side con Tailwind CSS (CDN) y JS vanilla.

| Archivo | Acción |
|---------|--------|
| `web/templates/base.html` | Layout base |
| `web/templates/home.html` | Inicio y destacados |
| `web/templates/products.html` | Catálogo con filtros |
| `web/templates/product_detail.html` | Detalle de producto |
| `web/templates/cart.html` | Carrito y checkout |
| `web/templates/login.html` | Formulario login |
| `web/templates/register.html` | Formulario registro |
| `web/templates/admin/dashboard.html` | Dashboard admin |
| `web/static/css/app.css` | Estilos complementarios |
| `web/static/js/app.js` | Fetch API y carrito |
| `web/static/js/auth.js` | Manejo de JWT y refresh |

**Verificación:**
- [ ] Vistas renderizan sin errores 404 en recursos estáticos.

---

## Fase 9: Integración y Pruebas End-to-End
**Objetivo:** Conectar router completo en `cmd/server/main.go`, pruebas de integración y `curl_tests.sh`.

| Archivo | Acción |
|---------|--------|
| `cmd/server/main.go` | Router `chi/v5`, montaje de `/api/v1/*` y vistas HTML, graceful shutdown |
| `tests/integration_test.go` | Flujo completo con `httptest` y SQLite |
| `tests/curl_tests.sh` | Validación CLI contra servidor levantado |

**Verificación final:**
- [x] **Fase 0–5:** Base, BD SQLite, `auth`, `products`, `cart`, `orders`
- [x] **Fase 6:** Módulo `internal/payments` (`PasarelaPago`, `PasarelaTarjeta`, `PasarelaTransferencia`, webhook HMAC idempotente)
- [x] **Fase 7:** Módulo `internal/admin` (dashboard, gestión de usuarios/roles y listado de órdenes)
- [x] **Fase 8:** Frontend (`web/templates/*`, `web/static/js/*`, `web/templates/admin/dashboard.html`)
- [x] **Fase 9:** Integración completa de los **8 servicios web** en `cmd/server/main.go` y pruebas unitarias en PASS
