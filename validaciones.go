// validaciones.go
//
// Controla que un registro tenga datos correctos.
//
// Validaciones:
//  1. El código tiene que ser numérico.
//  2. El importe tiene que ser numérico y mayor a cero.

package main

import "strconv"

// Validar revisa un registro.
// Si está bien, devuelve un texto vacío ("").
// Si está mal, devuelve un texto con el motivo del rechazo.
func Validar(reg Registro) string {

	// Validación 1: el código tiene que ser numérico.
	// strconv.Atoi convierte un texto a número entero.
	// Si el texto no es un número, "err" queda con un valor distinto de nil.
	_, err := strconv.Atoi(reg.Codigo)
	if err != nil {
		return "código no numérico: " + reg.Codigo
	}

	// Validación 2: el importe tiene que ser numérico y mayor a cero.
	importe, err := strconv.Atoi(reg.Importe)
	if err != nil {
		return "importe no numérico: " + reg.Importe
	}
	if importe <= 0 {
		return "importe en cero"
	}

	// Pasó las dos validaciones.
	return ""
}
