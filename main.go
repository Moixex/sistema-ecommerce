package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"sistema-ecommerce/handlers"
)

func main() {

	// Inicializar la tienda.
	tienda := &handlers.Tienda{}

	// Recuperar los datos almacenados en archivos JSON.
	if err := tienda.CargarDatos(); err != nil {
		log.Fatalf("Error al cargar los datos: %v", err)
	}

	fmt.Println("Datos cargados correctamente")

	// Crear el enrutador HTTP.
	mux := http.NewServeMux()

	// Mostrar la interfaz web.
	mux.HandleFunc("/inicio", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/index.html")
	})

	// Servicio 1 y 2: registrar y listar productos.
	mux.HandleFunc("/productos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			tienda.RegistrarProducto(w, r)
		case http.MethodGet:
			tienda.ListarProductos(w, r)
		default:
			handlers.ResponderJSON(w, http.StatusMethodNotAllowed,
				map[string]string{"error": "Método no permitido"})
		}
	})

	// Servicio 3: buscar productos.
	mux.HandleFunc("/productos/buscar", tienda.BuscarProducto)

	// Servicio 4: actualizar inventario.
	mux.HandleFunc("/inventario", tienda.ActualizarInventario)

	// Servicio 5 y 6: registrar y listar clientes.
	mux.HandleFunc("/clientes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			tienda.RegistrarCliente(w, r)
		case http.MethodGet:
			tienda.ListarClientes(w, r)
		default:
			handlers.ResponderJSON(w, http.StatusMethodNotAllowed,
				map[string]string{"error": "Método no permitido"})
		}
	})

	// Servicio 7: crear pedidos.
	mux.HandleFunc("/pedidos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			tienda.CrearPedido(w, r)
		case http.MethodGet:
			tienda.ListarPedidos(w, r)
		default:
			handlers.ResponderJSON(w, http.StatusMethodNotAllowed,
				map[string]string{"error": "Método no permitido"})
		}
	})

	// Ruta principal del servidor.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		handlers.ResponderJSON(w, http.StatusOK, map[string]string{
			"mensaje": "Sistema de Gestión de E-commerce funcionando correctamente",
			"estado":  "Servidor activo",
		})
	})

	// Configuración del servidor.
	servidor := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Println("======================================")
	fmt.Println(" SISTEMA DE GESTION DE E-COMMERCE")
	fmt.Println("======================================")
	fmt.Println("Servidor iniciado correctamente")
	fmt.Println("Direccion: http://localhost:8080")
	fmt.Println("Presiona Ctrl + C para detener el servidor")
	fmt.Println("======================================")

	log.Fatal(servidor.ListenAndServe())
}
