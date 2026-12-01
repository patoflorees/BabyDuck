# BabyDuck — compilador en Go

Entrega 1: scanner + parser · Entrega 2: semántica de variables · Entrega 3: cuádruplos · Entrega 4: direcciones virtuales, condiciones, ciclos y funciones · Entrega 5: máquina virtual

Patricio Flores García · A00837334 · TC3002B Compiladores

Scanner y parser de BabyDuck generados con **ANTLR 4 (target Go)** a partir de
`grammar/BabyDuck.g4`.

## Estructura

```
babyduck/
├── grammar/BabyDuck.g4        ← expresiones regulares + gramática (fuente única)
├── parser/                    ← código Go GENERADO por ANTLR (no editar a mano)
├── compiler/
│   ├── compiler.go            ← Tokenize / Parse / Compilar / errores en español
│   ├── scanner_test.go        ← casos TL-01 … TL-19
│   ├── parser_test.go         ← casos TS-xx, TE-xx, TI-xx
│   ├── semantica_test.go      ← casos TV-xx, TX-xx, TD-01, TC-xx
│   └── cuadruplos_test.go     ← casos TQ-xx, TT-xx
├── semantica/                 ← ENTREGA 2
│   ├── cubo.go                ← tipos y cubo semántico
│   ├── directorio.go          ← directorio de funciones y tablas de variables
│   ├── puntos.go              ← puntos neurálgicos PN1…PN8 y validaciones
│   ├── pilas.go               ← Pila, Operando, Cuadruplo y FilaCuadruplos
│   ├── cuadruplos.go          ← PN9…PN20: expresiones y estatutos lineales
│   ├── memoria.go             ← direcciones virtuales y tabla de constantes (Entrega 4)
│   ├── control.go             ← PN21…PN28: programa, if y while (Entrega 4)
│   ├── llamadas.go            ← PN8, PN29, PN30: llamadas a funciones (Entrega 4)
│   └── pilas_test.go          ← casos TP-xx
├── vm/                        ← ENTREGA 5: máquina virtual
│   ├── memoria.go             ← Memoria, Marco, Constantes y Traducir(dirección)
│   ├── maquina.go             ← MaquinaVirtual: leer, escribir y Ejecutar
│   └── maquina_test.go        ← casos TR-xx
├── cmd/babyduck/main.go       ← CLI
├── testdata/valid/*.bd        ← programas que deben aceptarse
├── testdata/invalid/*.bd      ← programas que deben rechazarse
├── testdata/cuadruplos/*.bd   ← programas para desplegar la fila de cuádruplos
├── tools/                     ← aquí va el .jar de ANTLR
└── generate.sh
```

## Requisitos

- Go 1.22 o superior
- Java 11 o superior (solo para regenerar el parser)
- `antlr-4.13.1-complete.jar` en `tools/` (https://www.antlr.org/download).
  La versión del jar debe coincidir con la del runtime de Go (`v4.13.1` en `go.mod`).

## Uso

```bash
go mod tidy                     # descarga el runtime github.com/antlr4-go/antlr/v4
./generate.sh                   # solo si cambias BabyDuck.g4
go test ./... -v                # corre el plan de pruebas
go run ./cmd/babyduck testdata/valid/03_factorial.bd
go run ./cmd/babyduck -tokens -tree testdata/valid/08_formato_libre.bd
go run ./cmd/babyduck -tablas testdata/valid/05_funciones_tipadas.bd
go run ./cmd/babyduck -cuads testdata/cuadruplos/01_aritmetica.bd
go run ./cmd/babyduck -run testdata/cuadruplos/07_funciones.bd   # ejecuta el programa
```

Salida con error (código de salida 1):

```
testdata/invalid/01_falta_punto_coma.bd:Error sintáctico [5:5]: falta ';' antes de 'print'
✗ testdata/invalid/01_falta_punto_coma.bd: 1 error(es)
```
