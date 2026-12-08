package models

import (
	"errors"
	"strings"
)

type Cliente struct {
	id       int
	nombre   string
	correo   string
	telefono string
}

// NuevoCliente crea un cliente y valida sus datos.
func NuevoCliente(id int, nombre, correo, telefono string) (Cliente, error) {
	if id <= 0 {
		return Cliente{}, errors.New("el ID debe ser mayor a cero")
	}

	if strings.TrimSpace(nombre) == "" {
		return Cliente{}, errors.New("el nombre es obligatorio")
	}

	if !strings.Contains(correo, "@") {
		return Cliente{}, errors.New("el correo no es válido")
	}

	if strings.TrimSpace(telefono) == "" {
		return Cliente{}, errors.New("el teléfono es obligatorio")
	}

	return Cliente{
		id:       id,
		nombre:   strings.TrimSpace(nombre),
		correo:   strings.TrimSpace(correo),
		telefono: strings.TrimSpace(telefono),
	}, nil
}

func (c Cliente) GetID() int {
	return c.id
}

func (c Cliente) GetNombre() string {
	return c.nombre
}

func (c Cliente) GetCorreo() string {
	return c.correo
}

func (c Cliente) GetTelefono() string {
	return c.telefono
}
