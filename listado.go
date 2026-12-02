// listado.go
//
// Graba el listado final en un archivo de texto.
//
// El archivo tiene tres partes:
//  1. Encabezado.
//  2. Un renglón por cada registro válido y el total.
//  3. Los registros rechazados con su motivo.

package main

import (
	"fmt"
	"os"
	"strconv"
)

// GuardarListado crea el archivo "ruta" y escribe el listado.
// Recibe los registros válidos y los mensajes de los rechazados.
// Devuelve un error si no pudo crear el archivo.
func GuardarListado(ruta string, validos []Registro, rechazados []string) error {

	// Crear el archivo de salida. Si ya existe, se reemplaza.
	salida, err := os.Create(ruta)
	if err != nil {
		return err
	}
	// "defer" hace que el archivo se cierre al terminar esta función.
	defer salida.Close()

	// fmt.Fprintf escribe texto en el archivo.
	// Formatos usados:
	//   %-6s   texto de 6 lugares, alineado a la izquierda
	//   %-20s  texto de 20 lugares, alineado a la izquierda
	//   %12s   texto de 12 lugares, alineado a la derecha
	//   %12.2f número de 12 lugares con 2 decimales
	//   %d     número entero
	//   \n     salto de línea

	// 1. Encabezado
	fmt.Fprintf(salida, "LISTADO DE CLIENTES\n")
	fmt.Fprintf(salida, "==========================================\n")
	fmt.Fprintf(salida, "%-6s %-20s %12s\n", "CODIGO", "NOMBRE", "IMPORTE")
	fmt.Fprintf(salida, "------------------------------------------\n")

	// 2. Detalle y total
	total := 0.0

	for _, reg := range validos {
		// El importe viene como texto en centavos: "0000150050".
		// Se pasa a número y se divide por 100: 1500.50
		// (ya fue validado, por eso no se controla el error).
		centavos, _ := strconv.Atoi(reg.Importe)
		importe := float64(centavos) / 100

		fmt.Fprintf(salida, "%-6s %-20s %12.2f\n", reg.Codigo, reg.Nombre, importe)
		total = total + importe
	}

	fmt.Fprintf(salida, "------------------------------------------\n")
	fmt.Fprintf(salida, "%-27s %12.2f\n", "TOTAL", total)
	fmt.Fprintf(salida, "Registros válidos: %d\n", len(validos))

	// 3. Rechazados
	fmt.Fprintf(salida, "\nRegistros rechazados: %d\n", len(rechazados))
	for _, mensaje := range rechazados {
		fmt.Fprintf(salida, "  %s\n", mensaje)
	}

	return nil
}
