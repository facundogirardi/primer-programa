// registro.go
//
// Define cómo es una línea del archivo de entrada y cómo se separa en campos.
//
// Layout de cada línea (35 caracteres):
//
//	Campo    Posiciones  Largo  Contenido
//	Codigo     1 a 5       5    numérico
//	Nombre     6 a 25     20    texto, completado con espacios
//	Importe   26 a 35     10    numérico, los 2 últimos dígitos son decimales
//
// Ejemplo:
//
//	00001JUAN PEREZ          0000150050
//	Codigo = "00001"   Nombre = "JUAN PEREZ"   Importe = "0000150050" (1500.50)

package main

import "strings"

// Registro guarda los campos de una línea del archivo.
// Todos los campos se guardan como texto, tal cual vienen en el archivo.
type Registro struct {
	Codigo  string
	Nombre  string
	Importe string
}

// LeerRegistro recibe una línea del archivo y devuelve sus campos separados.
func LeerRegistro(linea string) Registro {
	// Si la línea tiene menos de 35 caracteres, se completa con espacios.
	// Así siempre se pueden tomar las posiciones sin que el programa falle.
	if len(linea) < 35 {
		linea = linea + strings.Repeat(" ", 35-len(linea))
	}

	var reg Registro

	// linea[a:b] toma los caracteres desde la posición a hasta la b-1,
	// contando desde 0. Por eso las posiciones 1 a 5 se escriben [0:5].
	reg.Codigo = linea[0:5]
	reg.Nombre = strings.TrimSpace(linea[5:25]) // TrimSpace quita los espacios sobrantes
	reg.Importe = linea[25:35]

	return reg
}
