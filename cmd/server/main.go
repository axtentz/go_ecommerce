package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/axtentz/go_ecommerce/internal/admin"
	"github.com/axtentz/go_ecommerce/internal/auth"
	"github.com/axtentz/go_ecommerce/internal/cart"
	"github.com/axtentz/go_ecommerce/internal/orders"
	"github.com/axtentz/go_ecommerce/internal/payments"
	"github.com/axtentz/go_ecommerce/internal/products"
	"github.com/axtentz/go_ecommerce/pkg/config"
	"github.com/axtentz/go_ecommerce/pkg/database"
	"github.com/axtentz/go_ecommerce/pkg/middleware"
	"github.com/axtentz/go_ecommerce/pkg/utils"
	"github.com/go-chi/chi/v5"
)

func main() {
	cfg, err := config.Cargar()
	if err != nil {
		log.Fatalf("error cargando configuración: %v", err)
	}

	bd, err := database.Abrir(cfg.RutaBD)
	if err != nil {
		log.Fatalf("error abriendo base de datos: %v", err)
	}
	defer bd.Close()

	if err := database.EjecutarMigraciones(bd, cfg.CarpetaMigraciones); err != nil {
		log.Fatalf("error ejecutando migraciones: %v", err)
	}

	repoAuth := auth.NuevoRepositorio(bd)
	servicioAuth := auth.NuevoServicio(repoAuth, cfg.SecretoJWT, cfg.EmisorJWT, cfg.AudienciaJWT)
	handlerAuth := auth.NuevoHandler(servicioAuth)

	repoProductos := products.NuevoRepositorio(bd)
	servicioProductos := products.NuevoServicio(repoProductos)
	handlerProductos := products.NuevoHandler(servicioProductos)

	repoCarrito := cart.NuevoRepositorio(bd)
	servicioCarrito := cart.NuevoServicio(repoCarrito)
	handlerCarrito := cart.NuevoHandler(servicioCarrito)

	repoOrdenes := orders.NuevoRepositorio(bd)
	servicioOrdenes := orders.NuevoServicio(repoOrdenes)
	handlerOrdenes := orders.NuevoHandler(servicioOrdenes)

	repoPagos := payments.NuevoRepositorio(bd)
	pasarelaTarjeta := &payments.PasarelaTarjeta{SecretoWebhook: cfg.SecretoWebhook}
	pasarelaTransferencia := &payments.PasarelaTransferencia{}
	servicioPagos := payments.NuevoServicio(repoPagos, cfg.SecretoWebhook, pasarelaTarjeta, pasarelaTransferencia)
	handlerPagos := payments.NuevoHandler(servicioPagos)

	repoAdmin := admin.NuevoRepositorio(bd)
	servicioAdmin := admin.NuevoServicio(repoAdmin)
	handlerAdmin := admin.NuevoHandler(servicioAdmin)

	ctx := context.Background()
	if err := servicioAuth.AsegurarAdmin(ctx, "Administrador", cfg.CorreoAdmin, cfg.ClaveAdmin); err != nil {
		log.Fatalf("error creando admin inicial: %v", err)
	}
	if err := cargarDatosIniciales(ctx, repoProductos); err != nil {
		log.Printf("aviso cargando catálogo inicial: %v", err)
	}

	web, err := nuevoControladorWeb(servicioProductos, cfg.CarpetaPlantillas)
	if err != nil {
		log.Fatalf("error cargando plantillas web: %v", err)
	}

	r := chi.NewRouter()
	r.Use(middleware.RecuperarPanico)
	r.Use(middleware.RegistroPeticiones)
	r.Use(middleware.CORS)
	r.Use(middleware.LimitePeticiones(120))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := bd.PingContext(r.Context()); err != nil {
			utils.EscribirJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":   "error",
				"database": "unavailable",
			})
			return
		}
		utils.EscribirJSON(w, http.StatusOK, map[string]string{
			"status":   "ok",
			"database": "ok",
		})
	})

	archivosEstaticos := http.FileServer(http.Dir(cfg.CarpetaEstaticos))
	r.Handle("/static/*", http.StripPrefix("/static/", archivosEstaticos))

	r.Get("/", web.Inicio)
	r.Get("/products", web.Productos)
	r.Get("/products/{id}", web.DetalleProducto)
	r.Get("/cart", web.Carrito)
	r.Get("/login", web.Login)
	r.Get("/register", web.Registro)
	r.Get("/admin", web.Admin)

	mwAuth := middleware.RequiereAuth(cfg.SecretoJWT, cfg.EmisorJWT, cfg.AudienciaJWT)

	r.Route("/api/v1", func(api chi.Router) {
		api.Route("/auth", func(ar chi.Router) {
			handlerAuth.RegistrarRutas(ar, mwAuth)
		})
		handlerProductos.RegistrarRutas(api, mwAuth, middleware.RequiereAdmin)
		handlerCarrito.RegistrarRutas(api, mwAuth)
		handlerOrdenes.RegistrarRutas(api, mwAuth, middleware.RequiereAdmin)
		handlerPagos.RegistrarRutas(api, mwAuth, middleware.RequiereAdmin)
		handlerAdmin.RegistrarRutas(api, mwAuth, middleware.RequiereAdmin)
	})

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Servidor escuchando en http://localhost:%s", cfg.Puerto)
		if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("error en servidor: %v", err)
		}
	}()

	parar := make(chan os.Signal, 1)
	signal.Notify(parar, syscall.SIGINT, syscall.SIGTERM)
	<-parar

	ctxApagado, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	if err := servidor.Shutdown(ctxApagado); err != nil {
		log.Printf("error al apagar servidor: %v", err)
	}
	log.Println("Servidor detenido")
}

func cargarDatosIniciales(ctx context.Context, repo *products.Repositorio) error {
	categorias, err := repo.ListarCategorias(ctx)
	if err != nil {
		return err
	}
	// Si ya hay categorías en la BD, no volvemos a insertar datos de ejemplo
	if len(categorias) > 0 {
		return nil
	}

	c1, err := repo.CrearCategoria(ctx, "Electrónica", "Dispositivos y gadgets")
	if err != nil {
		return err
	}
	c2, err := repo.CrearCategoria(ctx, "Accesorios", "Periféricos y cables")
	if err != nil {
		return err
	}
	c3, err := repo.CrearCategoria(ctx, "Computación", "Equipos y componentes")
	if err != nil {
		return err
	}
	c4, err := repo.CrearCategoria(ctx, "Audio", "Audífonos, micrófonos y parlantes")
	if err != nil {
		return err
	}

	ejemplos := []products.SolicitudCrearProducto{
		{CategoriaID: c3.ID, Nombre: "ThinkPad T480 Reacondicionada", Descripcion: "Intel Core i5-8250U, 16GB RAM, 512GB NVMe", Precio: 349.99, Stock: 8, ImagenURL: "/static/images/laptop-thinkpad.jpg"},
		{CategoriaID: c2.ID, Nombre: "Teclado Mecánico 75%", Descripcion: "Switches táctiles, layout US, USB-C", Precio: 69.50, Stock: 15, ImagenURL: "/static/images/teclado-mecanico.jpg"},
		{CategoriaID: c2.ID, Nombre: "Mouse Inalámbrico Ergonómico", Descripcion: "Sensor óptico 4000 DPI, batería recargable", Precio: 35.00, Stock: 25, ImagenURL: "/static/images/mouse-inalambrico.jpg"},
		{CategoriaID: c1.ID, Nombre: "Monitor IPS 24 pulgadas", Descripcion: "Full HD 1080p, 75Hz, HDMI y DisplayPort", Precio: 159.00, Stock: 10, ImagenURL: "/static/images/monitor-ips.jpg"},
		{CategoriaID: c2.ID, Nombre: "Hub USB-C 7 en 1", Descripcion: "HDMI 4K, Ethernet Gigabit, 2x USB 3.0, PD 100W", Precio: 42.00, Stock: 20, ImagenURL: "/static/images/hub-usbc.jpg"},
		{CategoriaID: c3.ID, Nombre: "SSD NVMe 1TB PCIe 4.0", Descripcion: "Lectura hasta 7000 MB/s con disipador", Precio: 89.99, Stock: 12, ImagenURL: "/static/images/ssd-nvme.jpg"},
		{CategoriaID: c4.ID, Nombre: "Audífonos Over-Ear Bluetooth ANC", Descripcion: "Cancelación activa de ruido, 35h de batería, carga USB-C", Precio: 79.90, Stock: 14, ImagenURL: "/static/images/audifonos-anc.jpg"},
		{CategoriaID: c1.ID, Nombre: "Webcam Full HD 1080p con Micrófono", Descripcion: "Enfoque automático, corrección de luz y clip universal", Precio: 45.00, Stock: 18, ImagenURL: "/static/images/webcam-1080p.jpg"},
		{CategoriaID: c3.ID, Nombre: "Memoria RAM DDR4 16GB 3200MHz", Descripcion: "Módulo SO-DIMM para laptop, bajo consumo y alto rendimiento", Precio: 38.50, Stock: 22, ImagenURL: "/static/images/ram-ddr4.jpg"},
		{CategoriaID: c2.ID, Nombre: "Base Refrigerante para Laptop", Descripcion: "Doble ventilador silencioso, altura ajustable y 2 puertos USB", Precio: 28.00, Stock: 16, ImagenURL: "/static/images/base-laptop.jpg"},
	}

	for _, p := range ejemplos {
		if _, err := repo.Crear(ctx, p); err != nil {
			return err
		}
	}
	return nil
}
