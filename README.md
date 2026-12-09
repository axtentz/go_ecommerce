# Tienda Virtual en Go (`go_ecommerce`)

¡Hola! Este es mi proyecto de tienda virtual desarrollado en Go (Golang) para el curso. La idea principal fue armar un e-commerce completo desde cero, usando Go puro con la librería estándar y SQLite como base de datos, enfocándome en una arquitectura limpia, modular y fácil de entender.

## ¿Qué tecnologías estoy usando?

- **Lenguaje:** Go (1.21+)
- **Base de datos:** SQLite3 (`modernc.org/sqlite` para evitar problemas con CGO)
- **Frontend:** HTML5, CSS y plantillas nativas de Go (`html/template`) con un diseño moderno.
- **Autenticación:** JWT (JSON Web Tokens) y contraseñas hasheadas con bcrypt.

## Estructura del Proyecto

El código está organizado siguiendo una estructura modular bastante limpia:

```text
├── cmd/
│   └── server/          # Punto de entrada principal (main.go, web.go)
├── internal/
│   ├── auth/            # Lógica de usuarios, registro y login con JWT
│   ├── products/        # Gestión del catálogo de productos y categorías
│   ├── cart/            # Lógica del carrito de compras
│   └── orders/          # Gestión y procesamiento de órdenes
├── pkg/
│   ├── config/          # Carga de variables de entorno
│   ├── database/        # Conexión y configuración de SQLite
│   ├── middleware/      # Middlewares de autenticación y CORS
│   └── utils/           # Funciones de ayuda general
├── migrations/          # Scripts SQL de migración (001_init.sql, 002_indexes.sql)
└── web/
    ├── templates/       # Vistas HTML (páginas y componentes)
    └── static/          # Archivos CSS, JS e imágenes
```

## ¿Qué ya funciona y está listo?

- **Sistema de Cuentas:** Registro de usuarios e inicio de sesión seguro usando JWT y contraseñas cifradas con bcrypt.
- **Catálogo de Productos:** Visualización de productos, filtrado por categorías y detalles individuales conectados directamente a SQLite.
- **Lógica de Backend:** Todo el soporte de backend para el carrito de compras y la creación de órdenes está programado y probado.

## ¿Qué falta por terminar (en progreso)?

- **Frontend del Carrito:** Pulir la conexión del botón de "Agregar al carrito" en algunas vistas y los controles de cantidad (+/-) de los productos.
- **Checkout:** Conectar los formularios finales del flujo de pago y confirmar la orden visualmente en la interfaz web.
- **Futuras mejoras:** Dejaré para más adelante los pagos con pasarelas externas y un panel de administración completo.

## ¿Cómo ponerlo a andar localmente?

1. Clonar el repositorio:
   ```bash
   git clone https://github.com/axtentz/go_ecommerce.git
   cd go_ecommerce
   ```

2. Copiar el archivo de configuración de ejemplo y ajustarlo si es necesario:
   ```bash
   cp .env.example .env
   ```

3. Ejecutar el servidor:
   ```bash
   go run cmd/server/main.go cmd/server/web.go
   ```

4. Abrir en el navegador: `http://localhost:8080`

---
¡Cualquier sugerencia o duda sobre el código es bienvenida!
