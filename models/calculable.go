package models

// Calculable define el comportamiento de los elementos
// que pueden calcular un importe.
type Calculable interface {
	CalcularTotal() float64
}

// CalcularImporte recibe cualquier elemento que implemente
// la interfaz Calculable.
func CalcularImporte(elemento Calculable) float64 {
	return elemento.CalcularTotal()
}
