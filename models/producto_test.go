package models

import "testing"

func TestNuevoProductoValido(t *testing.T) {
	producto, err := NuevoProducto(1, "Laptop", 500, 10)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if producto.GetNombre() != "Laptop" {
		t.Errorf("Se esperaba Laptop, se obtuvo %s", producto.GetNombre())
	}

	if producto.GetPrecio() != 500 {
		t.Errorf("Se esperaba precio 500, se obtuvo %f", producto.GetPrecio())
	}

	if producto.GetStock() != 10 {
		t.Errorf("Se esperaba stock 10, se obtuvo %d", producto.GetStock())
	}
}

func TestNuevoProductoPrecioInvalido(t *testing.T) {
	_, err := NuevoProducto(1, "Laptop", 0, 10)

	if err == nil {
		t.Error("Se esperaba un error por precio inválido")
	}
}

func TestNuevoProductoStockNegativo(t *testing.T) {
	_, err := NuevoProducto(1, "Laptop", 500, -1)

	if err == nil {
		t.Error("Se esperaba un error por stock negativo")
	}
}
