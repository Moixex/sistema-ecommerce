package models

import "errors"

type Pedido struct {
	id             int
	clienteID      int
	productoID     int
	nombreProducto string
	cantidad       int
	total          float64
}

// NuevoPedido crea un pedido y valida sus datos.
func NuevoPedido(id, clienteID, productoID int, nombreProducto string, cantidad int, total float64) (Pedido, error) {
	if id <= 0 {
		return Pedido{}, errors.New("el ID del pedido debe ser mayor a cero")
	}

	if clienteID <= 0 || productoID <= 0 {
		return Pedido{}, errors.New("el cliente y el producto deben ser válidos")
	}

	if nombreProducto == "" {
		return Pedido{}, errors.New("el nombre del producto es obligatorio")
	}

	if cantidad <= 0 {
		return Pedido{}, errors.New("la cantidad debe ser mayor a cero")
	}

	if total <= 0 {
		return Pedido{}, errors.New("el total debe ser mayor a cero")
	}

	return Pedido{
		id:             id,
		clienteID:      clienteID,
		productoID:     productoID,
		nombreProducto: nombreProducto,
		cantidad:       cantidad,
		total:          total,
	}, nil
}

func (p Pedido) GetID() int {
	return p.id
}

func (p Pedido) GetClienteID() int {
	return p.clienteID
}

func (p Pedido) GetProductoID() int {
	return p.productoID
}

func (p Pedido) GetNombreProducto() string {
	return p.nombreProducto
}

func (p Pedido) GetCantidad() int {
	return p.cantidad
}

func (p Pedido) GetTotal() float64 {
	return p.total
}

// CalcularTotal calcula el importe total del pedido.
func (p Pedido) CalcularTotal() float64 {
	return p.total
}
