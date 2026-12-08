package services

import (
	"errors"

	"sistema-ecommerce/models"
)

// RegistrarPedido agrega un pedido si su ID no está repetido.
func RegistrarPedido(pedidos []models.Pedido, pedido models.Pedido) ([]models.Pedido, error) {
	for _, p := range pedidos {
		if p.GetID() == pedido.GetID() {
			return pedidos, errors.New("el pedido ya está registrado")
		}
	}

	return append(pedidos, pedido), nil
}

// ListarPedidos devuelve el historial de pedidos.
func ListarPedidos(pedidos []models.Pedido) []models.Pedido {
	return pedidos
}
