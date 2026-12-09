# Arquitectura del Sistema - `go_ecommerce`

En este documento detallo cómo organicé la arquitectura y el diseño técnico de mi tienda virtual en Go (`github.com/axtentz/go_ecommerce`).

## 1. Visión General

El proyecto sigue una separación clara por paquetes dentro de la carpeta `internal/` y `pkg/`, manteniendo la lógica de negocio desacoplada de la capa de transporte HTTP y de la base de datos.

```mermaid
graph TD
    Client["Navegador / Cliente Web"] --> HTTP["Capa HTTP (cmd/server/web.go)"]
    HTTP --> Auth["internal/auth (JWT / Usuarios)"]
    HTTP --> Products["internal/products (Catálogo)"]
    HTTP --> Cart["internal/cart (Carrito)"]
    HTTP --> Orders["internal/orders (Órdenes)"]
    
    Auth --> DB[(SQLite / data/ecommerce.db)]
    Products --> DB
    Cart --> DB
    Orders --> DB
```

## 2. Componentes Principales

### Punto de Entrada (`cmd/server/`)
- Contiene `main.go` para la inicialización general, lectura de configuración y arranque del servidor HTTP.
- Contiene `web.go` para el registro de rutas web, manejo de archivos estáticos y renderizado de plantillas HTML.

### Núcleo de Negocio (`internal/`)
- **`auth/`**: Maneja el registro de usuarios, el inicio de sesión, la generación de tokens JWT y la verificación de contraseñas con bcrypt.
- **`products/`**: Administra el catálogo de artículos, la búsqueda, el filtrado por categorías y la obtención de detalles.
- **`cart/`**: Controla los ítems agregados al carrito por cada usuario.
- **`orders/`**: Se encarga de transformar el carrito en una orden firme y registrar su estado.

### Paquetes Compartidos (`pkg/`)
- **`config/`**: Lee las variables de entorno de forma segura.
- **`database/`**: Inicializa la conexión con SQLite usando `modernc.org/sqlite`.
- **`middleware/`**: Agrega capas de seguridad como la validación de tokens JWT y protección general.
- **`utils/`**: Funciones auxiliares comunes para respuestas JSON y manejo de errores.

## 3. Base de Datos y Migraciones

La aplicación utiliza SQLite para mantener todo autocontenido y fácil de probar localmente. Las migraciones se encuentran en la carpeta `migrations/`:
- `001_init.sql`: Crea las tablas principales de usuarios, productos, categorías, carrito y órdenes.
- `002_indexes.sql`: Agrega índices para acelerar las consultas frecuentes en el catálogo y los carritos.

## 4. Estado Actual del Desarrollo

- **Funcional:** Autenticación completa (JWT + bcrypt), catálogo de productos con SQLite, filtrado por categorías y backend de carrito/órdenes.
- **En Progreso:** Conexión completa de los botones del frontend (agregar al carrito, selectores de cantidad) y el flujo visual del checkout.
- **Pendiente / Futuro:** Pasarelas de pago externas y panel de administración completo.
