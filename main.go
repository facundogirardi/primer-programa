// main.go
//
// Programa principal. Es lo primero que se ejecuta.
//
// Pasos:
//  1. Abre el archivo de entrada.
//  2. Lee una línea por vez y, por cada una:
//     - LeerRegistro  (registro.go)     separa los campos.
//     - Validar       (validaciones.go) controla los datos.
//     - La guarda como válida o como rechazada.
//  3. GuardarListado (listado.go) graba el resultado en el archivo de salida.

package main

import (
	"bufio"
	"fmt"
	"os"
)

// Nombres de los archivos de entrada y salida.
const archivoEntrada = "datos/clientes.txt"
const archivoSalida = "listado.txt"

func main() {

	// 1. Abrir el archivo de entrada.
	entrada, err := os.Open(archivoEntrada)
	if err != nil {
		fmt.Println("No se pudo abrir el archivo:", err)
		return
	}
	// "defer" hace que el archivo se cierre al terminar el programa.
	defer entrada.Close()

	// Listas donde se van guardando los resultados.
	var validos []Registro  // registros correctos
	var rechazados []string // mensajes de los registros con error

	// 2. Leer el archivo línea por línea.
	lector := bufio.NewScanner(entrada)
	numeroLinea := 0

	// lector.Scan() pasa a la siguiente línea.
	// Cuando no hay más líneas, el ciclo termina.
	for lector.Scan() {
		numeroLinea = numeroLinea + 1
		linea := lector.Text() // texto de la línea actual

		// Las líneas vacías se saltean.
		if linea == "" {
			continue
		}

		// Separar los campos de la línea.
		reg := LeerRegistro(linea)

		// Validar el registro.
		motivo := Validar(reg)

		if motivo == "" {
			// Sin motivo de rechazo: es válido.
			validos = append(validos, reg)
		} else {
			// Con motivo: se guarda el mensaje con el número de línea.
			mensaje := fmt.Sprintf("línea %d: %s", numeroLinea, motivo)
			rechazados = append(rechazados, mensaje)
		}
	}

	// Controlar que la lectura haya terminado sin errores.
	if lector.Err() != nil {
		fmt.Println("Error leyendo el archivo:", lector.Err())
		return
	}

	// 3. Grabar el listado.
	err = GuardarListado(archivoSalida, validos, rechazados)
	if err != nil {
		fmt.Println("No se pudo grabar el listado:", err)
		return
	}

	fmt.Println("Listado grabado en", archivoSalida)
	fmt.Println("Válidos:", len(validos), " Rechazados:", len(rechazados))
}
