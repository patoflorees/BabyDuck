// babyduck compila un archivo .bd.
//
//	go run ./cmd/babyduck [-tokens] [-tree] [-tablas] [-cuads] [-run] programa.bd
package main

import (
	"flag"
	"fmt"
	"os"

	"babyduck/compiler"
	"babyduck/vm"
)

func main() {
	showTokens := flag.Bool("tokens", false, "imprime la lista de tokens reconocidos por el scanner")
	showTree := flag.Bool("tree", false, "imprime el árbol de derivación generado por el parser")
	showTablas := flag.Bool("tablas", false, "imprime el directorio de funciones y las tablas de variables")
	showCuads := flag.Bool("cuads", false, "imprime la fila de cuádruplos")
	run := flag.Bool("run", false, "ejecuta el programa en la máquina virtual")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "uso: babyduck [-tokens] [-tree] [-tablas] [-cuads] [-run] archivo.bd")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	path := flag.Arg(0)
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo leer el archivo:", err)
		os.Exit(2)
	}

	if *showTokens {
		toks, _ := compiler.Tokenize(string(src))
		fmt.Println("== Tokens ==")
		for _, t := range toks {
			fmt.Println(t)
		}
		fmt.Println()
	}

	res := compiler.Compilar(string(src))

	if *showTree && res.OK() {
		fmt.Println("== Árbol de derivación ==")
		fmt.Print(compiler.TreeString(res))
		fmt.Println()
	}

	if *showTablas && res.Dir != nil {
		fmt.Println("== Directorio de funciones y tablas de variables ==")
		fmt.Print(res.Dir)
		fmt.Println("\n== Tabla de constantes ==")
		fmt.Print(res.Ctes)
		fmt.Println()
	}

	if *showCuads && res.OK() {
		fmt.Println("== Fila de cuádruplos ==")
		fmt.Print(res.Cuads)
		fmt.Println()
	}

	if !res.OK() {
		for _, d := range res.Diagnostics {
			fmt.Fprintf(os.Stderr, "%s: %s\n", path, d)
		}
		fmt.Fprintf(os.Stderr, "✗ %s: %d error(es)\n", path, len(res.Diagnostics))
		os.Exit(1)
	}
	if *run {
		maquina := vm.Nueva(res.Cuads.Lista(), res.Dir, res.Ctes, os.Stdin, os.Stdout)
		if err := maquina.Ejecutar(); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			os.Exit(1)
		}
		return
	}
	fmt.Printf("✓ %s: análisis léxico, sintáctico y semántico correcto\n", path)
}
