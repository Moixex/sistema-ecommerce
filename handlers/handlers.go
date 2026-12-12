package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"sistema-ecommerce/models"
	"sistema-ecommerce/services"
	"sistema-ecommerce/storage"
)

// Tienda administra los datos compartidos del sistema.
type Tienda struct {
	mu        sync.RWMutex
	Productos []models.Producto
	Clientes  []models.Cliente
	Pedidos   []models.Pedido
}

// ProductoJSON representa un producto en formato JSON.
type ProductoJSON struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

// ConvertirProducto transforma un modelo en JSON.
func ConvertirProducto(p models.Producto) ProductoJSON {
	return ProductoJSON{
		ID:     p.GetID(),
		Nombre: p.GetNombre(),
		Precio: p.GetPrecio(),
		Stock:  p.GetStock(),
	}
}

// ResponderJSON envía respuestas en formato JSON.
func ResponderJSON(w http.ResponseWriter, codigo int, datos interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}

// CargarDatos recupera los registros almacenados en archivos JSON.
func (t *Tienda) CargarDatos() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	var productos []ProductoJSON
	var clientes []ClienteJSON
	var pedidos []PedidoJSON

	if err := storage.Cargar("data/productos.json", &productos); err != nil {
		return fmt.Errorf("error al cargar productos: %w", err)
	}

	if err := storage.Cargar("data/clientes.json", &clientes); err != nil {
		return fmt.Errorf("error al cargar clientes: %w", err)
	}

	if err := storage.Cargar("data/pedidos.json", &pedidos); err != nil {
		return fmt.Errorf("error al cargar pedidos: %w", err)
	}

	t.Productos = make([]models.Producto, 0, len(productos))
	t.Clientes = make([]models.Cliente, 0, len(clientes))
	t.Pedidos = make([]models.Pedido, 0, len(pedidos))

	for _, p := range productos {
		producto, err := models.NuevoProducto(
			p.ID, p.Nombre, p.Precio, p.Stock,
		)
		if err != nil {
			return fmt.Errorf("producto guardado inválido: %w", err)
		}
		t.Productos = append(t.Productos, producto)
	}

	for _, c := range clientes {
		cliente, err := models.NuevoCliente(
			c.ID, c.Nombre, c.Correo, c.Telefono,
		)
		if err != nil {
			return fmt.Errorf("cliente guardado inválido: %w", err)
		}
		t.Clientes = append(t.Clientes, cliente)
	}

	for _, p := range pedidos {
		pedido, err := models.NuevoPedido(
			p.ID,
			p.ClienteID,
			p.ProductoID,
			p.NombreProducto,
			p.Cantidad,
			p.Total,
		)
		if err != nil {
			return fmt.Errorf("pedido guardado inválido: %w", err)
		}
		t.Pedidos = append(t.Pedidos, pedido)
	}

	return nil
}

// guardarDatos almacena los tres tipos de registros en JSON.
// Se ejecuta mientras el bloqueo de escritura de Tienda está activo.
func (t *Tienda) guardarDatos() error {
	productos := make([]ProductoJSON, 0, len(t.Productos))
	clientes := make([]ClienteJSON, 0, len(t.Clientes))
	pedidos := make([]PedidoJSON, 0, len(t.Pedidos))

	for _, p := range t.Productos {
		productos = append(productos, ConvertirProducto(p))
	}

	for _, c := range t.Clientes {
		clientes = append(clientes, ConvertirCliente(c))
	}

	for _, p := range t.Pedidos {
		pedidos = append(pedidos, ConvertirPedido(p))
	}

	if err := storage.Guardar("data/productos.json", productos); err != nil {
		return fmt.Errorf("error al guardar productos: %w", err)
	}

	if err := storage.Guardar("data/clientes.json", clientes); err != nil {
		return fmt.Errorf("error al guardar clientes: %w", err)
	}

	if err := storage.Guardar("data/pedidos.json", pedidos); err != nil {
		return fmt.Errorf("error al guardar pedidos: %w", err)
	}

	return nil
}

// RegistrarProducto registra un producto nuevo.
func (t *Tienda) RegistrarProducto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	var datos ProductoJSON

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON inválido",
		})
		return
	}

	producto, err := models.NuevoProducto(
		datos.ID, datos.Nombre, datos.Precio, datos.Stock,
	)

	if err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	nuevos, err := services.RegistrarProducto(t.Productos, producto)
	if err != nil {
		ResponderJSON(w, http.StatusConflict, map[string]string{
			"error": err.Error(),
		})
		return
	}

	t.Productos = nuevos

	if err := t.guardarDatos(); err != nil {
		ResponderJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	ResponderJSON(w, http.StatusCreated, map[string]interface{}{
		"mensaje":  "Producto registrado correctamente",
		"producto": ConvertirProducto(producto),
	})
}

// ListarProductos devuelve todos los productos.
func (t *Tienda) ListarProductos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	resultado := make([]ProductoJSON, 0, len(t.Productos))

	for _, p := range t.Productos {
		resultado = append(resultado, ConvertirProducto(p))
	}

	ResponderJSON(w, http.StatusOK, resultado)
}

// BuscarProducto busca un producto por su ID.
func (t *Tienda) BuscarProducto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "ID inválido",
		})
		return
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	producto, err := services.BuscarProductoPorID(t.Productos, id)
	if err != nil {
		ResponderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	ResponderJSON(w, http.StatusOK, ConvertirProducto(producto))
}

// ActualizarInventario modifica las existencias de un producto.
func (t *Tienda) ActualizarInventario(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	var datos struct {
		ID    int `json:"id"`
		Stock int `json:"stock"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON inválido",
		})
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	nuevos, err := services.ActualizarInventario(
		t.Productos, datos.ID, datos.Stock,
	)

	if err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	t.Productos = nuevos

	if err := t.guardarDatos(); err != nil {
		ResponderJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	producto, err := services.BuscarProductoPorID(t.Productos, datos.ID)
	if err != nil {
		ResponderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	ResponderJSON(w, http.StatusOK, map[string]interface{}{
		"mensaje":  "Inventario actualizado correctamente",
		"producto": ConvertirProducto(producto),
	})
}
