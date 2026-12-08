package services

import (
	"errors"

	"sistema-ecommerce/models"
)

// RegistrarCliente agrega un cliente si su ID no está registrado.
func RegistrarCliente(clientes []models.Cliente, cliente models.Cliente) ([]models.Cliente, error) {
	for _, c := range clientes {
		if c.GetID() == cliente.GetID() {
			return clientes, errors.New("el cliente ya está registrado")
		}
	}

	return append(clientes, cliente), nil
}

// ListarClientes devuelve todos los clientes.
func ListarClientes(clientes []models.Cliente) []models.Cliente {
	return clientes
}

// BuscarCliente busca un cliente mediante su ID.
func BuscarCliente(clientes []models.Cliente, id int) (models.Cliente, error) {
	for _, cliente := range clientes {
		if cliente.GetID() == id {
			return cliente, nil
		}
	}

	return models.Cliente{}, errors.New("cliente no encontrado")
}
