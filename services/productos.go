package services

import (
	"errors"
	"sistema-ecommerce/models"
)

// Registra un producto y comprueba que no exista su ID.
func RegistrarProducto(productos []models.Producto, producto models.Producto) ([]models.Producto, error) {
	for _, p := range productos {
		if p.GetID() == producto.GetID() {
			return productos, errors.New("el producto ya existe")
		}
	}

	return append(productos, producto), nil
}

// Devuelve la lista de productos.
func ListarProductos(productos []models.Producto) []models.Producto {
	return productos
}

// Busca un producto por su nombre.
func BuscarProducto(productos []models.Producto, nombre string) (models.Producto, error) {
	for _, producto := range productos {
		if producto.GetNombre() == nombre {
			return producto, nil
		}
	}

	return models.Producto{}, errors.New("producto no encontrado")
}

// Busca un producto mediante su identificador.
func BuscarProductoPorID(productos []models.Producto, id int) (models.Producto, error) {
	if id <= 0 {
		return models.Producto{}, errors.New("el ID debe ser mayor a cero")
	}

	for _, producto := range productos {
		if producto.GetID() == id {
			return producto, nil
		}
	}

	return models.Producto{}, errors.New("producto no encontrado")
}

// Actualiza las existencias de un producto.
func ActualizarInventario(productos []models.Producto, id int, stock int) ([]models.Producto, error) {
	if stock < 0 {
		return productos, errors.New("el stock no puede ser negativo")
	}

	nuevosProductos := make([]models.Producto, len(productos))
	copy(nuevosProductos, productos)

	for i := range nuevosProductos {
		if nuevosProductos[i].GetID() == id {
			err := nuevosProductos[i].SetStock(stock)
			if err != nil {
				return productos, err
			}

			return nuevosProductos, nil
		}
	}

	return productos, errors.New("producto no encontrado")
}

// Crea un pedido y descuenta las unidades del inventario.
func CrearPedido(productos []models.Producto, id int, cantidad int) ([]models.Producto, float64, error) {
	if cantidad <= 0 {
		return productos, 0, errors.New("la cantidad debe ser mayor a cero")
	}

	nuevosProductos := make([]models.Producto, len(productos))
	copy(nuevosProductos, productos)

	for i := range nuevosProductos {
		producto := nuevosProductos[i]

		if producto.GetID() == id {
			if producto.GetStock() < cantidad {
				return productos, 0, errors.New("stock insuficiente")
			}

			total := producto.GetPrecio() * float64(cantidad)

			err := nuevosProductos[i].SetStock(producto.GetStock() - cantidad)
			if err != nil {
				return productos, 0, err
			}

			return nuevosProductos, total, nil
		}
	}

	return productos, 0, errors.New("producto no encontrado")
}
