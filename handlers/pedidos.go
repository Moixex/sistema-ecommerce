package handlers

import (
	"encoding/json"
	"net/http"

	"sistema-ecommerce/models"
	"sistema-ecommerce/services"
)

// PedidoJSON permite enviar y recibir pedidos mediante JSON.
type PedidoJSON struct {
	ID             int     `json:"id"`
	ClienteID      int     `json:"cliente_id"`
	ProductoID     int     `json:"producto_id"`
	NombreProducto string  `json:"nombre_producto"`
	Cantidad       int     `json:"cantidad"`
	Total          float64 `json:"total"`
}

// ConvertirPedido transforma un modelo Pedido en JSON.
func ConvertirPedido(p models.Pedido) PedidoJSON {
	return PedidoJSON{
		ID:             p.GetID(),
		ClienteID:      p.GetClienteID(),
		ProductoID:     p.GetProductoID(),
		NombreProducto: p.GetNombreProducto(),
		Cantidad:       p.GetCantidad(),
		Total:          p.GetTotal(),
	}
}

// CrearPedido registra un pedido y actualiza el inventario.
func (t *Tienda) CrearPedido(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	var datos struct {
		ID         int `json:"id"`
		ClienteID  int `json:"cliente_id"`
		ProductoID int `json:"producto_id"`
		Cantidad   int `json:"cantidad"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON inválido",
		})
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	cliente, err := services.BuscarCliente(t.Clientes, datos.ClienteID)
	if err != nil {
		ResponderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	producto, err := services.BuscarProductoPorID(t.Productos, datos.ProductoID)
	if err != nil {
		ResponderJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	nuevosProductos, total, err := services.CrearPedido(
		t.Productos,
		datos.ProductoID,
		datos.Cantidad,
	)

	if err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	pedido, err := models.NuevoPedido(
		datos.ID,
		cliente.GetID(),
		producto.GetID(),
		producto.GetNombre(),
		datos.Cantidad,
		total,
	)

	if err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	nuevosPedidos, err := services.RegistrarPedido(t.Pedidos, pedido)
	if err != nil {
		ResponderJSON(w, http.StatusConflict, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// Conservar los datos anteriores por si falla el almacenamiento.
	productosAnteriores := t.Productos
	pedidosAnteriores := t.Pedidos

	// Actualizar los registros en memoria.
	t.Productos = nuevosProductos
	t.Pedidos = nuevosPedidos

	// Guardar automáticamente los datos en archivos JSON.
	if err := t.guardarDatos(); err != nil {
		// Restaurar los registros anteriores si ocurre un error.
		t.Productos = productosAnteriores
		t.Pedidos = pedidosAnteriores

		ResponderJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "No se pudo guardar el pedido: " + err.Error(),
		})
		return
	}

	ResponderJSON(w, http.StatusCreated, map[string]interface{}{
		"mensaje": "Pedido creado correctamente",
		"cliente": cliente.GetNombre(),
		"pedido":  ConvertirPedido(pedido),
	})
}

// ListarPedidos devuelve el historial de pedidos.
func (t *Tienda) ListarPedidos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	resultado := []PedidoJSON{}

	for _, p := range services.ListarPedidos(t.Pedidos) {
		resultado = append(resultado, ConvertirPedido(p))
	}

	ResponderJSON(w, http.StatusOK, resultado)
}
