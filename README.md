# Listado de clientes (formato fijo)

Programa en Go que lee un archivo `.txt` de formato fijo, valida cada línea y graba un listado en `listado.txt`.

```
cd primer-programa
go run .
```

Por pantalla se muestra un resumen:

```
Listado grabado en listado.txt
Válidos: 3  Rechazados: 2
```

## Objetivo

- Primer programa en Go: leer un archivo de **formato fijo**, validar cada registro y emitir un listado, como en un batch de mainframe.
- Es el ejemplo mínimo; [listado-go](https://github.com/facundogirardi/listado-go) es la versión completa.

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

## Cómo levantarlo

Requisito: [Go](https://go.dev/dl/) 1.22 o superior.

```bash
git clone https://github.com/facundogirardi/primer-programa && cd primer-programa
go run .        # lee datos/clientes.txt y genera listado.txt
go test ./...
```

## Flujo de trabajo con Git

- `main` es la rama estable: siempre compila y pasa los tests.
- Cada cambio se hace en una rama corta que sale de `main`, con un prefijo según el tipo: `feat/`, `fix/`, `docs/` o `chore/`.
- Los commits son chicos y describen qué cambia y por qué (por ejemplo, `fix: redondeo de importes negativos`).
- Se abre un Pull Request contra `main`. GitHub Actions corre `gofmt`, `go vet`, los tests con `-race` y el build. Se mergea solo con el CI en verde.

```bash
git switch main && git pull
git switch -c feat/mi-cambio
# cambios + tests; antes de subir, lo mismo que corre el CI:
gofmt -l .          # no tiene que listar nada
go vet ./...
go test -race ./...
git add -A && git commit -m "feat: descripción del cambio"
git push -u origin feat/mi-cambio
gh pr create --fill
```

<!-- portfolio:start -->

---

### Más proyectos

Este repo forma parte de mi portfolio de **Go, Cloud (GCP), Python e IA aplicada a la modernización mainframe**.

| Proyecto | Qué hace | Stack |
|---|---|---|
| [legacy2go-ai](https://github.com/facundogirardi/legacy2go-ai) | Traduce Natural, COBOL y JCL a Go idiomático usando Claude | Go · IA |
| [mainframe-mcp](https://github.com/facundogirardi/mainframe-mcp) | Servidor MCP para que agentes de IA analicen JCL de z/OS | Python · MCP |
| [recordlayout-web](https://github.com/facundogirardi/recordlayout-web) | Diseños de registro COBOL/Natural en la web ([demo](https://recordlayout-web-copognmqpa-uc.a.run.app/#ejemplo=MOVIM.cbl)) | Go · TypeScript · Cloud Run |
| [recordlayout](https://github.com/facundogirardi/recordlayout) | CLI de diseños de registro a JSON/CSV con totales | Go |
| [gcp-mainframe-ingest](https://github.com/facundogirardi/gcp-mainframe-ingest) | Pipeline serverless GCS → Eventarc → Cloud Run → BigQuery con Terraform | Go · GCP |
| [go-scraper](https://github.com/facundogirardi/go-scraper) | Crawler concurrente con CLI y versión web en tiempo real ([demo](https://go-scraper-web-copognmqpa-uc.a.run.app)) | Go · TypeScript · Cloud Run |
| [mfconv](https://github.com/facundogirardi/mfconv) | Conversor de archivos mainframe (EBCDIC, COMP-3) a CSV/JSONL | Rust |
| [go-para-natural](https://github.com/facundogirardi/go-para-natural) | Curso de Go para programadores Natural/ADABAS | Go |

[Perfil de GitHub](https://github.com/facundogirardi) · [CV](https://storage.googleapis.com/cv-facundo-2026/CV-Facundo-Girardi.pdf) · [LinkedIn](https://www.linkedin.com/in/facundo-girardi/)
<!-- portfolio:end -->
