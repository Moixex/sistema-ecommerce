# 🛒 Sistema de Gestión de E-commerce

## 1. Descripción del proyecto

El **Sistema de Gestión de E-commerce** es una aplicación web desarrollada en el lenguaje de programación Go (Golang), cuyo propósito es facilitar la administración de productos, clientes, pedidos e inventario dentro de un entorno de comercio electrónico.

El sistema permite registrar y consultar productos, administrar información de clientes, generar pedidos y actualizar automáticamente las existencias de los productos vendidos. Además, incorpora una interfaz web que facilita la interacción con las diferentes funcionalidades.

Para conservar la información, utiliza archivos JSON como mecanismo de almacenamiento persistente, permitiendo recuperar los registros cuando se reinicia el servidor.

## 2. Objetivo general

Desarrollar un sistema de gestión de comercio electrónico utilizando Go, aplicando conceptos de programación orientada a objetos, encapsulamiento, interfaces, manejo de errores, concurrencia y servicios web para administrar productos, clientes, pedidos e inventario.

## 3. Tecnologías utilizadas

- **Go (Golang):** lenguaje principal para desarrollar la lógica del sistema.
- **HTML5:** estructura de la interfaz web.
- **CSS3:** diseño y presentación visual.
- **JavaScript:** interacción entre la interfaz y el servidor.
- **JSON:** intercambio y almacenamiento de información.
- **HTTP:** comunicación mediante servicios web.
- **Postman:** pruebas de los servicios y solicitudes HTTP.
- **Git y GitHub:** control de versiones y alojamiento del código fuente.

## 4. Funcionalidades principales

### Gestión de productos
- Registrar nuevos productos.
- Consultar productos disponibles.
- Buscar productos mediante su identificador.
- Actualizar las existencias del inventario.
- Validar precios y cantidades de stock.

### Gestión de clientes
- Registrar clientes.
- Almacenar nombres, correos electrónicos y teléfonos.
- Consultar los clientes registrados.
- Validar la información ingresada.

### Gestión de pedidos
- Crear pedidos asociados a clientes y productos.
- Calcular automáticamente el importe total.
- Consultar el historial de pedidos.
- Verificar la disponibilidad de productos.
- Descontar automáticamente las unidades vendidas del inventario.
- Rechazar pedidos cuando no existe stock suficiente.

### Almacenamiento de información
El sistema utiliza archivos JSON para almacenar los registros de productos, clientes y pedidos. Los datos se guardan automáticamente cuando se realizan operaciones de registro o actualización y se recuperan al iniciar nuevamente el servidor.

## 5. Servicios web implementados

La aplicación dispone de ocho operaciones HTTP principales:

| N.º | Método | Endpoint | Función |
|---|---|---|---|
| 1 | POST | `/productos` | Registrar productos |
| 2 | GET | `/productos` | Listar productos |
| 3 | GET | `/productos/buscar?id=1` | Buscar producto por ID |
| 4 | PUT | `/inventario` | Actualizar inventario |
| 5 | POST | `/clientes` | Registrar clientes |
| 6 | GET | `/clientes` | Listar clientes |
| 7 | POST | `/pedidos` | Crear pedidos |
| 8 | GET | `/pedidos` | Consultar pedidos |

Todos los servicios utilizan el formato JSON para recibir y devolver información.

## 6. Estructura del proyecto

```text
sistema-ecommerce/
│
├── data/
│   ├── productos.json
│   ├── clientes.json
│   └── pedidos.json
│
├── handlers/
│   ├── handlers.go
│   ├── cliente.go
│   └── pedidos.go
│
├── models/
│   ├── calculable.go
│   ├── cliente.go
│   ├── pedido.go
│   ├── producto.go
│   ├── cliente_test.go
│   ├── pedido_test.go
│   └── producto_test.go
│
├── services/
│   ├── cliente.go
│   ├── pedidos.go
│   └── productos.go
│
├── storage/
│   └── json.go
│
├── templates/
│   └── index.html
│
├── main.go
├── go.mod
├── README.md
└── .gitignore
```

### Descripción de los directorios

- **handlers:** administra las solicitudes HTTP y conecta la interfaz con la lógica del sistema.
- **models:** contiene las estructuras y reglas de validación de productos, clientes y pedidos.
- **services:** implementa las operaciones de gestión y las reglas del negocio.
- **storage:** administra la lectura y escritura de los archivos JSON.
- **templates:** contiene la interfaz web del sistema.
- **data:** almacena los registros persistentes de la aplicación.

## 7. Conceptos de programación aplicados

Durante el desarrollo se aplicaron diferentes conceptos de programación:

- **Programación orientada a objetos:** organización de la lógica mediante modelos y responsabilidades diferenciadas.
- **Encapsulamiento:** utilización de atributos privados y métodos públicos para controlar el acceso a los datos.
- **Interfaces:** implementación de la interfaz `Calculable` para definir el cálculo de importes.
- **Manejo de errores:** validación de datos y control de situaciones incorrectas.
- **Concurrencia:** utilización de goroutines proporcionadas por el servidor HTTP y mecanismos de sincronización mediante `sync.RWMutex`.
- **Serialización JSON:** conversión de información para su almacenamiento e intercambio.
- **Modularidad:** separación del sistema en modelos, servicios, controladores y almacenamiento.

## 8. Instalación y ejecución

### Requisitos previos

- Tener instalado Go (Golang).
- Tener instalado Visual Studio Code u otro editor.
- Tener Git para gestionar el repositorio.

### Clonar el repositorio

```bash
git clone https://github.com/Moixex/sistema-ecommerce.git
```

### Ingresar a la carpeta

```bash
cd sistema-ecommerce
```

### Ejecutar las pruebas

```bash
go test ./...
```

### Revisar el código

```bash
go vet ./...
```

### Iniciar el servidor

```bash
go run .
```

Una vez iniciado, se puede acceder a la aplicación desde el navegador mediante:

http://localhost:8080/inicio

## 9. Pruebas y validaciones

Durante las pruebas funcionales se verificaron las operaciones de registro, consulta, actualización de inventario y creación de pedidos.

También se realizaron pruebas automatizadas sobre los modelos:

- Productos: registro válido, precio inválido y stock negativo.
- Clientes: registro válido, correo inválido e identificador inválido.
- Pedidos: registro válido, cantidad inválida y total inválido.

Hasta el momento se han ejecutado satisfactoriamente nueve pruebas automatizadas.

Adicionalmente, se comprobó que el sistema rechaza pedidos cuando no existe suficiente inventario y que los datos almacenados en JSON se recuperan correctamente después de reiniciar el servidor.

## 10. Posibles mejoras futuras

Entre las mejoras que se podrían implementar posteriormente se encuentran:

- Integración con una base de datos relacional.
- Autenticación y gestión de usuarios.
- Implementación de roles y permisos.
- Incorporación de reportes de ventas.
- Visualización gráfica de estadísticas.
- Integración de pasarelas de pago.
- Mejoras en la seguridad y protección de la información.

## 11. Conclusión

El desarrollo del Sistema de Gestión de E-commerce permitió aplicar los conocimientos adquiridos durante el estudio de programación en Go, integrando conceptos como encapsulamiento, interfaces, estructuras de datos, manejo de errores, concurrencia y servicios web.

La aplicación desarrollada permite administrar productos, clientes, pedidos e inventario mediante una interfaz web, incorporando además almacenamiento persistente en archivos JSON.

Este proyecto representa una aplicación práctica de los fundamentos de programación y constituye una base que puede ampliarse posteriormente con nuevas funcionalidades y tecnologías.

## 12. Información del proyecto

- **Proyecto:** Sistema de Gestión de E-commerce.
- **Lenguaje:** Go (Golang).
- **Modalidad:** Desarrollo individual.
- **Repositorio:** https://github.com/Moixex/sistema-ecommerce
- **Autor:** Ariel Moises Ratto Anchundia.
