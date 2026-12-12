
package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Guardar escribe información en un archivo JSON.
func Guardar(ruta string, datos interface{}) error {
	directorio := filepath.Dir(ruta)

	if err := os.MkdirAll(directorio, 0755); err != nil {
		return err
	}

	archivo, err := json.MarshalIndent(datos, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(ruta, archivo, 0644)
}

// Cargar recupera información desde un archivo JSON.
func Cargar(ruta string, destino interface{}) error {
	archivo, err := os.ReadFile(ruta)

	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if len(archivo) == 0 {
		return nil
	}

	return json.Unmarshal(archivo, destino)
}
