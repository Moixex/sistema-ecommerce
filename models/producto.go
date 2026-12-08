package models

import "errors"

// Producto representa un artículo de la tienda.
type Producto struct {
	id     int
	nombre string
	precio float64
	stock  int
}

// NuevoProducto crea un producto con validaciones.
func NuevoProducto(id int, nombre string, precio float64, stock int) (Producto, error) {
	if id <= 0 {
		return Producto{}, errors.New("el ID debe ser mayor a cero")
	}
	if nombre == "" {
		return Producto{}, errors.New("el nombre es obligatorio")
	}
	if precio <= 0 {
		return Producto{}, errors.New("el precio debe ser mayor a cero")
	}
	if stock < 0 {
		return Producto{}, errors.New("el stock no puede ser negativo")
	}

	return Producto{
		id:     id,
		nombre: nombre,
		precio: precio,
		stock:  stock,
	}, nil
}

func (p Producto) GetID() int {
	return p.id
}

func (p Producto) GetNombre() string {
	return p.nombre
}

func (p Producto) GetPrecio() float64 {
	return p.precio
}

func (p Producto) GetStock() int {
	return p.stock
}

// Modifica el stock después de validar la cantidad.
func (p *Producto) SetStock(stock int) error {
	if stock < 0 {
		return errors.New("el stock no puede ser negativo")
	}

	p.stock = stock
	return nil
}
