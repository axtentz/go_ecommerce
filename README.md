# Sistema de Gestión de E-Commerce Monolítico en Go

## Descripción del Proyecto

Este proyecto es un sistema monolítico de gestión de e-commerce desarrollado en **Go (Golang)** con el router **Chi v5** y base de datos **SQLite** (`modernc.org/sqlite` sobre `database/sql`, sin CGO). El sistema gestiona productos, categorías, usuarios, carrito persistente, pedidos, pagos simulados con webhooks HMAC, panel administrativo y vistas HTML server-side.

**Contexto académico:** Desarrollado como proyecto de *Ingeniería de Software* en Ingeniería en Sistemas Computacionales, aplicando arquitectura limpia modular, principios SOLID, diseño relacional y buenas prácticas en Go estándar.

---

## Tabla de Contenido

1. [Descripción del Proyecto](#descripción-del-proyecto)
2. [Stack Tecnológico](#stack-tecnológico)
3. [Requisitos Previos](#requisitos-previos)
4. [Instalación y Ejecución](#instalación-y-ejecución)
5. [Estructura del Proyecto](#estructura-del-proyecto)
6. [Módulos del Sistema](#módulos-del-sistema)
7. [Endpoints API y Vistas Web](#endpoints-api-y-vistas-web)
8. [Diagrama de Flujo de un Pedido](#diagrama-de-flujo-de-un-pedido)
9. [Tecnologías y Librerías Utilizadas](#tecnologías-y-librerías-utilizadas)
10. [Licencia](#licencia)

---

## Stack Tecnológico

| Tecnología | Versión / Paquete | Descripción |
|------------|-------------------|-------------|
| **Go** | 1.21+ (probado en 1.27.4) | Lenguaje de programación principal |
| **Chi** | `github.com/go-chi/chi/v5` | Router HTTP ligero compatible con `net/http` |
| **SQLite** | `modernc.org/sqlite` + `database/sql` | Base de datos relacional pura en Go (cero CGO) |
| **HTML Templates** | Go `html/template` | Renderizado server-side de vistas |
| **Tailwind CSS** | 3.x (CDN) + CSS/JS vanilla | Estilos utility-first e interactividad ligera |
| **JWT** | `github.com/golang-jwt/jwt/v5` | Autenticación stateless HS256 |
| **bcrypt** | `golang.org/x/crypto/bcrypt` | Hashing seguro de contraseñas |
| **dotenv** | `github.com/joho/godotenv` | Carga de variables desde `.env` |

---

## Requisitos Previos

- **Go** 1.21 o superior: `go version`
- **SQLite CLI** (opcional, para inspección local): `sqlite3 --version`
- **Git**: `git --version`

---

## Instalación y Ejecución

### 1. Inicializar / Clonar el repositorio

```bash
git clone https://github.com/axtentz/go_ecommerce.git
cd go_project1
go mod tidy
```

### 2. Configurar variables de entorno

Copia `.env.example` a `.env` o exporta las variables:

```bash
export DB_PATH="./data/ecommerce.db"
export JWT_SECRET="cambia-este-secreto-por-uno-de-al-menos-32-caracteres"
export PORT="8080"
```

### 3. Ejecutar el servidor

Las migraciones (`migrations/001_init.sql` y `migrations/002_indexes.sql`) se aplican automáticamente al iniciar:

```bash
go run ./cmd/server/main.go
```

Acceso en navegador: `http://localhost:8080`

### 4. Verificación y pruebas

```bash
go build ./...
go vet ./...
go test -v ./...
```

---

## Estructura del Proyecto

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

> Para detalles de contratos Go, ERD y ADRs, consulta [ARCHITECTURE.md](ARCHITECTURE.md) y [IMPLEMENTATION_PLAN.md](IMPLEMENTATION_PLAN.md).

---

## Módulos del Sistema

| # | Módulo | Paquete | Descripción |
|---|--------|---------|-------------|
| 1 | **Auth** | `internal/auth` | Registro, login, refresh token y logout con JWT (HS256) y bcrypt. |
| 2 | **Products** | `internal/products` | CRUD completo de productos y categorías, búsqueda y paginación. |
| 3 | **Cart** | `internal/cart` | Carrito persistido en SQLite (`cart_items`) por usuario autenticado. |
| 4 | **Orders** | `internal/orders` | Creación atómica de pedidos desde el carrito, descuento de stock y estados. |
| 5 | **Payments** | `internal/payments` | Simulador `StripeMock` en Go puro + verificación HMAC-SHA256 e idempotencia. |
| 6 | **Admin** | `internal/admin` | Dashboard de métricas, gestión de usuarios/roles y órdenes. |

---

## Endpoints API y Vistas Web

### Auth (`/api/v1/auth`)
- `POST /api/v1/auth/register` (Público)
- `POST /api/v1/auth/login` (Público)
- `POST /api/v1/auth/refresh` (Público)
- `POST /api/v1/auth/logout` (Auth)

### Categories & Products (`/api/v1/categories`, `/api/v1/products`)
- `GET /api/v1/categories` (Público)
- `POST /api/v1/categories` (Admin)
- `GET /api/v1/products` (Público)
- `GET /api/v1/products/{id}` (Público)
- `POST /api/v1/products` (Admin)
- `PUT /api/v1/products/{id}` (Admin)
- `DELETE /api/v1/products/{id}` (Admin)

### Cart (`/api/v1/cart`) — Requiere Auth
- `GET /api/v1/cart`
- `POST /api/v1/cart/items`
- `PUT /api/v1/cart/items/{id}`
- `DELETE /api/v1/cart/items/{id}`
- `DELETE /api/v1/cart`

### Orders (`/api/v1/orders`) — Requiere Auth
- `POST /api/v1/orders`
- `GET /api/v1/orders`
- `GET /api/v1/orders/{id}`
- `POST /api/v1/orders/{id}/cancel`
- `PUT /api/v1/orders/{id}/status` (Admin)

### Payments (`/api/v1/payments`)
- `POST /api/v1/payments/checkout` (Auth)
- `GET /api/v1/payments/{id}` (Auth)
- `POST /api/v1/payments/webhook` (Firma HMAC)
- `POST /api/v1/payments/{id}/refund` (Admin)

### Admin (`/api/v1/admin`) — Requiere Admin
- `GET /api/v1/admin/dashboard`
- `GET /api/v1/admin/users`
- `PUT /api/v1/admin/users/{id}/role`
- `DELETE /api/v1/admin/users/{id}`
- `GET /api/v1/admin/orders`

### Vistas Web HTML
- `GET /`
- `GET /products`
- `GET /products/{id}`
- `GET /cart`
- `GET /login`
- `GET /register`
- `GET /admin`

---

## Diagrama de Flujo de un Pedido

```mermaid
flowchart TD
    A["Usuario autenticado\nselecciona productos"] --> B["Agrega al carrito\nPOST /api/v1/cart/items"]
    B --> C["Verifica disponibilidad\ny stock"]
    C --> D{¿Stock suficiente?}
    D -->|Sí| E["Crea pedido\nPOST /api/v1/orders"]
    D -->|No| F["Error 409 Conflict"]
    E --> G["Transacción atómica:\ncrea orden 'pending' y descuenta stock"]
    G --> H["Inicia pago\nPOST /api/v1/payments/checkout"]
    H --> I["Webhook HMAC\nPOST /api/v1/payments/webhook"]
    I --> J{¿Pago confirmado?}
    J -->|Sí| K["Actualiza orden a 'confirmed'"]
    J -->|No| L["Cancela orden y restaura stock"]
    K --> M["Actualiza estado a 'shipped' / 'delivered'"]
```

---

## Tecnologías y Librerías Utilizadas

Únicamente **5 dependencias externas** en `go.mod`:

| Librería | Paquete | Uso |
|----------|---------|-----|
| Chi | `github.com/go-chi/chi/v5` | Router HTTP |
| JWT | `github.com/golang-jwt/jwt/v5` | Tokens HS256 |
| Crypto | `golang.org/x/crypto` | Hash de contraseñas (`bcrypt`) |
| Dotenv | `github.com/joho/godotenv` | Carga de `.env` |
| SQLite | `modernc.org/sqlite` | Driver SQLite puro en Go (`database/sql`) |

---

## Licencia

Este proyecto se distribuye bajo la **Licencia MIT**.

```
MIT License

Copyright (c) 2024 Axel

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
