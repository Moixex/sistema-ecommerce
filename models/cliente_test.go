package models

import "testing"

func TestNuevoClienteValido(t *testing.T) {
	cliente, err := NuevoCliente(1, "Juan Pérez", "juan@gmail.com", "0991234567")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if cliente.GetNombre() != "Juan Pérez" {
		t.Errorf("Nombre incorrecto: %s", cliente.GetNombre())
	}

	if cliente.GetCorreo() != "juan@gmail.com" {
		t.Errorf("Correo incorrecto: %s", cliente.GetCorreo())
	}
}

func TestNuevoClienteCorreoInvalido(t *testing.T) {
	_, err := NuevoCliente(1, "Juan Pérez", "juangmail.com", "0991234567")

	if err == nil {
		t.Error("Se esperaba un error por correo inválido")
	}
}

func TestNuevoClienteIDInvalido(t *testing.T) {
	_, err := NuevoCliente(0, "Juan Pérez", "juan@gmail.com", "0991234567")

	if err == nil {
		t.Error("Se esperaba un error por ID inválido")
	}
}
