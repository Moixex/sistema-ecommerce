
package models

import "testing"

func TestNuevoPedidoValido(t *testing.T) {
    pedido, err := NuevoPedido(1, 1, 1, "Laptop", 2, 1000)

    if err != nil {
        t.Fatalf("No se esperaba un error: %v", err)
    }

    if pedido.GetCantidad() != 2 {
        t.Errorf("Se esperaba cantidad 2, se obtuvo %d", pedido.GetCantidad())
    }

    if pedido.GetTotal() != 1000 {
        t.Errorf("Se esperaba total 1000, se obtuvo %f", pedido.GetTotal())
    }
}

func TestNuevoPedidoCantidadInvalida(t *testing.T) {
    _, err := NuevoPedido(1, 1, 1, "Laptop", 0, 1000)

    if err == nil {
        t.Error("Se esperaba un error por cantidad inválida")
    }
}

func TestNuevoPedidoTotalInvalido(t *testing.T) {
    _, err := NuevoPedido(1, 1, 1, "Laptop", 2, 0)

    if err == nil {
        t.Error("Se esperaba un error por total inválido")
    }
}
