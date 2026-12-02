# Listado de clientes (formato fijo)

Programa en Go que lee un archivo `.txt` de formato fijo, valida cada línea y graba un listado en `listado.txt`.

```
cd nuevo/listado-go
go run .
```

Por pantalla se muestra un resumen:

```
Listado grabado en listado.txt
Válidos: 3  Rechazados: 2
```

## Archivos y funciones

| Archivo | Función / tipo | Qué hace | Quién lo llama | Cuándo |
|---|---|---|---|---|
| `go.mod` | — | Define el módulo y la versión de Go | Go, al compilar | Antes de ejecutar |
| `main.go` | `main()` | Abre el archivo, lo recorre y llama a las demás funciones | Go (inicio del programa) | 1 vez |
| `registro.go` | `Registro` (tipo) | Campos de una línea: Codigo, Nombre, Importe | — | — (solo define datos) |
| `registro.go` | `LeerRegistro()` | Separa la línea en campos por posición | `main()` | 1 vez **por línea** |
| `validaciones.go` | `Validar()` | Aplica las 2 validaciones. Devuelve `""` si está bien o el motivo del rechazo | `main()` | 1 vez **por línea** |
| `listado.go` | `GuardarListado()` | Graba encabezado, detalle, total y rechazados | `main()` | 1 vez, al final |
| `datos/clientes.txt` | — | Archivo de entrada | `main()` | Al inicio |
| `listado.txt` | — | Archivo de salida (se genera al ejecutar) | `GuardarListado()` | Al final |

## Orden de ejecución

```
main()                                         main.go
 │ abre datos/clientes.txt
 │
 │ por cada línea:
 │   ├─ LeerRegistro(linea)                    registro.go
 │   ├─ Validar(reg)                           validaciones.go
 │   └─ motivo vacío → validos
 │      con motivo   → rechazados
 │
 └─ GuardarListado("listado.txt", validos, rechazados)   listado.go
```

`LeerRegistro` y `Validar` están dentro del `for`, por eso se ejecutan una vez por línea.
`GuardarListado` está después del `for`, por eso se ejecuta una sola vez.

## Formato del archivo de entrada

| Campo | Posiciones | Largo | Contenido |
|---|---|---|---|
| Codigo | 1 a 5 | 5 | numérico |
| Nombre | 6 a 25 | 20 | texto |
| Importe | 26 a 35 | 10 | numérico, 2 decimales implícitos |

```
00001JUAN PEREZ          0000150050
Codigo = 00001   Nombre = JUAN PEREZ   Importe = 1500.50
```

## Validaciones

| # | Regla | Ejemplo rechazado | Mensaje |
|---|---|---|---|
| 1 | El código tiene que ser numérico | `0A003` | `código no numérico: 0A003` |
| 2 | El importe tiene que ser numérico y mayor a cero | `0000000000` | `importe en cero` |
