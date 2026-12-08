package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"sistema-ecommerce/models"
	"sistema-ecommerce/services"
)

var productos []models.Producto
var clientes []models.Cliente
var pedidos []models.Pedido

var lector = bufio.NewReader(os.Stdin)

// Lee los datos ingresados por el usuario.
func leerTexto(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

// Registra un producto utilizando encapsulación.
func registrarProducto() {
	fmt.Println("\n--- REGISTRAR PRODUCTO ---")

	nombre := leerTexto("Nombre: ")
	precioTexto := leerTexto("Precio: ")
	stockTexto := leerTexto("Stock: ")

	precio, err1 := strconv.ParseFloat(precioTexto, 64)
	stock, err2 := strconv.Atoi(stockTexto)

	if nombre == "" || err1 != nil || err2 != nil {
		fmt.Println("Datos incorrectos.")
		return
	}

	producto, err := models.NuevoProducto(
		len(productos)+1,
		nombre,
		precio,
		stock,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	nuevosProductos, err := services.RegistrarProducto(productos, producto)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	productos = nuevosProductos
	fmt.Println("Producto registrado correctamente.")
}

// Muestra los productos registrados.
func listarProductos() {
	fmt.Println("\n--- LISTA DE PRODUCTOS ---")

	if len(productos) == 0 {
		fmt.Println("No hay productos registrados.")
		return
	}

	for _, p := range services.ListarProductos(productos) {
		fmt.Printf("ID: %d | %s | $%.2f | Stock: %d\n",
			p.GetID(),
			p.GetNombre(),
			p.GetPrecio(),
			p.GetStock(),
		)
	}
}

// Busca un producto por su nombre.
func buscarProducto() {
	fmt.Println("\n--- BUSCAR PRODUCTO ---")

	nombre := leerTexto("Nombre del producto: ")

	producto, err := services.BuscarProducto(productos, nombre)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("ID: %d | %s | $%.2f | Stock: %d\n",
		producto.GetID(),
		producto.GetNombre(),
		producto.GetPrecio(),
		producto.GetStock(),
	)
}

// Actualiza el inventario de un producto.
func actualizarInventario() {
	fmt.Println("\n--- ACTUALIZAR INVENTARIO ---")

	if len(productos) == 0 {
		fmt.Println("No hay productos registrados.")
		return
	}

	listarProductos()

	idTexto := leerTexto("ID del producto: ")
	id, err1 := strconv.Atoi(idTexto)

	stockTexto := leerTexto("Nueva cantidad: ")
	stock, err2 := strconv.Atoi(stockTexto)

	if err1 != nil || err2 != nil {
		fmt.Println("Datos inválidos.")
		return
	}

	nuevosProductos, err := services.ActualizarInventario(
		productos,
		id,
		stock,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	productos = nuevosProductos
	fmt.Println("Inventario actualizado correctamente.")
}

// Registra un cliente utilizando encapsulación.
func registrarCliente() {
	fmt.Println("\n--- REGISTRAR CLIENTE ---")

	nombre := leerTexto("Nombre: ")
	correo := leerTexto("Correo: ")
	telefono := leerTexto("Teléfono: ")

	cliente, err := models.NuevoCliente(
		len(clientes)+1,
		nombre,
		correo,
		telefono,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	nuevosClientes, err := services.RegistrarCliente(clientes, cliente)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	clientes = nuevosClientes
	fmt.Println("Cliente registrado correctamente.")
}

// Lista los clientes registrados.
func listarClientes() {
	fmt.Println("\n--- LISTA DE CLIENTES ---")

	if len(clientes) == 0 {
		fmt.Println("No hay clientes registrados.")
		return
	}

	for _, c := range services.ListarClientes(clientes) {
		fmt.Printf("ID: %d | Nombre: %s | Correo: %s | Teléfono: %s\n",
			c.GetID(),
			c.GetNombre(),
			c.GetCorreo(),
			c.GetTelefono(),
		)
	}
}

// Crea un pedido y descuenta las unidades del inventario.
func crearPedido() {
	fmt.Println("\n--- CREAR PEDIDO ---")

	if len(clientes) == 0 || len(productos) == 0 {
		fmt.Println("Debe registrar al menos un cliente y un producto.")
		return
	}

	listarClientes()

	clienteTexto := leerTexto("ID del cliente: ")
	clienteID, err := strconv.Atoi(clienteTexto)

	if err != nil {
		fmt.Println("ID inválido.")
		return
	}

	cliente, err := services.BuscarCliente(clientes, clienteID)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	listarProductos()

	idTexto := leerTexto("ID del producto: ")
	id, err := strconv.Atoi(idTexto)

	if err != nil {
		fmt.Println("ID inválido.")
		return
	}

	cantidadTexto := leerTexto("Cantidad: ")
	cantidad, err := strconv.Atoi(cantidadTexto)

	if err != nil || cantidad <= 0 {
		fmt.Println("Cantidad inválida.")
		return
	}

	nuevosProductos, total, err := services.CrearPedido(
		productos,
		id,
		cantidad,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var nombreProducto string

	for _, p := range productos {
		if p.GetID() == id {
			nombreProducto = p.GetNombre()
			break
		}
	}

	pedido, err := models.NuevoPedido(
		len(pedidos)+1,
		cliente.GetID(),
		id,
		nombreProducto,
		cantidad,
		total,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	nuevosPedidos, err := services.RegistrarPedido(pedidos, pedido)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	productos = nuevosProductos
	pedidos = nuevosPedidos

	fmt.Println("\nPEDIDO GENERADO CORRECTAMENTE")
	fmt.Println("Cliente:", cliente.GetNombre())
	fmt.Println("Producto:", pedido.GetNombreProducto())
	fmt.Println("Cantidad:", pedido.GetCantidad())

	totalCalculado := models.CalcularImporte(pedido)

	fmt.Printf("Total: $%.2f\n", totalCalculado)
}

// Muestra el historial de pedidos.
func listarPedidos() {
	fmt.Println("\n--- HISTORIAL DE PEDIDOS ---")

	if len(pedidos) == 0 {
		fmt.Println("No existen pedidos registrados.")
		return
	}

	for _, p := range services.ListarPedidos(pedidos) {
		fmt.Printf("Pedido: %d | Cliente: %d | Producto: %s | Cantidad: %d | Total: $%.2f\n",
			p.GetID(),
			p.GetClienteID(),
			p.GetNombreProducto(),
			p.GetCantidad(),
			p.GetTotal(),
		)
	}
}

// Menú principal del sistema.
func menu() {
	for {
		fmt.Println("\n================================")
		fmt.Println(" SISTEMA DE GESTION E-COMMERCE")
		fmt.Println("================================")
		fmt.Println("1. Registrar producto")
		fmt.Println("2. Listar productos")
		fmt.Println("3. Buscar producto")
		fmt.Println("4. Actualizar inventario")
		fmt.Println("5. Registrar cliente")
		fmt.Println("6. Listar clientes")
		fmt.Println("7. Crear pedido")
		fmt.Println("8. Historial de pedidos")
		fmt.Println("9. Salir")

		opcion := leerTexto("Seleccione una opcion: ")

		switch opcion {
		case "1":
			registrarProducto()
		case "2":
			listarProductos()
		case "3":
			buscarProducto()
		case "4":
			actualizarInventario()
		case "5":
			registrarCliente()
		case "6":
			listarClientes()
		case "7":
			crearPedido()
		case "8":
			listarPedidos()
		case "9":
			fmt.Println("Gracias por utilizar el sistema.")
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func main() {
	menu()
}
