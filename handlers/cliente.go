package handlers

import (
	"encoding/json"
	"net/http"

	"sistema-ecommerce/models"
	"sistema-ecommerce/services"
)

// ClienteJSON permite recibir y enviar clientes mediante JSON.
type ClienteJSON struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Correo   string `json:"correo"`
	Telefono string `json:"telefono"`
}

// ConvertirCliente transforma un modelo Cliente en JSON.
func ConvertirCliente(c models.Cliente) ClienteJSON {
	return ClienteJSON{
		ID:       c.GetID(),
		Nombre:   c.GetNombre(),
		Correo:   c.GetCorreo(),
		Telefono: c.GetTelefono(),
	}
}

// RegistrarCliente registra un nuevo cliente.
func (t *Tienda) RegistrarCliente(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	var datos ClienteJSON

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON inválido",
		})
		return
	}

	cliente, err := models.NuevoCliente(
		datos.ID,
		datos.Nombre,
		datos.Correo,
		datos.Telefono,
	)

	if err != nil {
		ResponderJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	nuevos, err := services.RegistrarCliente(t.Clientes, cliente)

	if err != nil {
		ResponderJSON(w, http.StatusConflict, map[string]string{
			"error": err.Error(),
		})
		return
	}

	t.Clientes = nuevos

	// Guardar automáticamente los datos.
	if err := t.guardarDatos(); err != nil {
		ResponderJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Error al guardar el cliente: " + err.Error(),
		})
		return
	}

	ResponderJSON(w, http.StatusCreated, map[string]interface{}{
		"mensaje": "Cliente registrado correctamente",
		"cliente": ConvertirCliente(cliente),
	})
}

// ListarClientes devuelve todos los clientes registrados.
func (t *Tienda) ListarClientes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ResponderJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Método no permitido",
		})
		return
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	resultado := []ClienteJSON{}

	for _, c := range services.ListarClientes(t.Clientes) {
		resultado = append(resultado, ConvertirCliente(c))
	}

	ResponderJSON(w, http.StatusOK, resultado)
}
