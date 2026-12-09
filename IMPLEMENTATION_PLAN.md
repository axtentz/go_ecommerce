# Plan de Implementación - `go_ecommerce`

Acá organizo las fases y los pasos que fui siguiendo (y los que me faltan por completar) para construir mi tienda virtual en Go (`https://github.com/axtentz/go_ecommerce`).

## Fase 1: Estructuración y Base de Datos (Completada)
- [x] Definir la estructura de carpetas (`cmd/server`, `internal/*`, `pkg/*`, `migrations/`, `web/`).
- [x] Configurar el módulo Go (`github.com/axtentz/go_ecommerce`) y las dependencias base.
- [x] Crear los scripts de migración SQL (`migrations/001_init.sql` y `migrations/002_indexes.sql`).
- [x] Configurar la conexión con SQLite en `pkg/database/`.

## Fase 2: Autenticación y Catálogo (Completada)
- [x] Implementar el módulo `internal/auth` con registro, login, hashing con bcrypt y generación de tokens JWT.
- [x] Implementar el módulo `internal/products` para gestionar el catálogo y las categorías en SQLite.
- [x] Configurar los middlewares de seguridad y autenticación en `pkg/middleware/`.

## Fase 3: Carrito y Órdenes en Backend (Completada)
- [x] Desarrollar la lógica de negocio para el carrito de compras en `internal/cart`.
- [x] Desarrollar el procesamiento de órdenes en `internal/orders`.
- [x] Escribir pruebas unitarias y verificar el comportamiento del backend.

## Fase 4: Frontend e Interfaz Web (En Progreso)
- [x] Maquetar las vistas HTML y estilos en `web/templates/` y `web/static/`.
- [x] Conectar la visualización del catálogo y el login con las plantillas de Go en `cmd/server/web.go`.
- [ ] **En progreso:** Ajustar en el frontend los eventos del botón de agregar al carrito y los selectores de cantidad.
- [ ] **En progreso:** Conectar completamente el flujo visual del checkout con las órdenes.

## Fase 5: Pasarelas de Pago y Panel Admin (Para más adelante)
- [ ] Integrar pasarelas de pago externas.
- [ ] Construir un panel de administración completo para gestionar productos y pedidos.

---
Este plan me sirve de guía para ir avanzando paso a paso con el proyecto de forma ordenada.
