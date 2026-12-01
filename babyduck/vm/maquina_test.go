package vm_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"babyduck/compiler"
	"babyduck/vm"
)

// correr compila y ejecuta un programa con la entrada dada.
func correr(t *testing.T, src, entrada string) (string, error) {
	t.Helper()
	r := compiler.Compilar(src)
	if !r.OK() {
		t.Fatalf("errores de compilación: %v", r.Diagnostics)
	}
	var out strings.Builder
	err := vm.Nueva(r.Cuads.Lista(), r.Dir, r.Ctes, strings.NewReader(entrada), &out).Ejecutar()
	return out.String(), err
}

// TR-##: programas que se ejecutan y su salida esperada.
func TestEjecucion(t *testing.T) {
	casos := []struct {
		id, desc, src, entrada, salida string
	}{
		{"TR-01", "precedencia y paréntesis",
			"program p; main { print(2 + 3 * 4, (2 + 3) * 4, 10 - 4 - 3); } end", "",
			"14 20 3\n"},
		{"TR-02", "división int y float",
			"program p; main { print(7 / 2, 7 / 2.0, -7 / 2); } end", "",
			"3 3.5 -3\n"},
		{"TR-03", "relacionales dan 1 o 0",
			"program p; main { print(3 > 2, 3 < 2, 3 != 3, 2.5 > 2); } end", "",
			"1 0 0 1\n"},
		{"TR-04", "if con else",
			`program p; var a : int; main { a = 7;
			   if (a > 5) print("grande"); else print("chico");;
			   if (a < 5) print("no"); else print("si");; } end`, "",
			"grande\nsi\n"},
		{"TR-05", "while: suma de 1 a 10",
			`program p; var i, s : int; main { i = 1; s = 0;
			   while (i < 11) do [ s = s + i; i = i + 1; ]; print(s); } end`, "",
			"55\n"},
		{"TR-06", "ciclos anidados",
			`program p; var i, j : int; main { i = 1;
			   while (i < 4) do [ j = 1; while (j < 4) do [ print(i * j); j = j + 1; ]; i = i + 1; ]; } end`, "",
			"1\n2\n3\n2\n4\n6\n3\n6\n9\n"},
		{"TR-07", "función void con parámetros",
			`program p;
			 void linea(n : int, x : float) [ { print("n =", n, "x =", x); } ];
			 main { linea(3, 1.5); linea(4 + 1, 2); } end`, "",
			"n = 3 x = 1.5\nn = 5 x = 2.0\n"},
		{"TR-08", "función int con valor de retorno",
			`program p; var r : int;
			 int cuadrado(x : int) [ { cuadrado = x * x; } ];
			 main { r = cuadrado(5) + 1; print(r, cuadrado(cuadrado(2))); } end`, "",
			"26 16\n"},
		{"TR-09", "factorial recursivo",
			`program p;
			 int fact(n : int) [ { if (n < 2) fact = 1; else fact = n * fact(n - 1);; } ];
			 main { print(fact(5), fact(10)); } end`, "",
			"120 3628800\n"},
		{"TR-10", "fibonacci recursivo",
			`program p;
			 int fib(n : int) [ { if (n < 2) fib = n; else fib = fib(n - 1) + fib(n - 2);; } ];
			 main { print(fib(10), fib(15)); } end`, "",
			"55 610\n"},
		{"TR-11", "locales separadas de las globales",
			`program p; var x : int;
			 void cambia(y : int) [ var x : int; { x = y * 100; print("local", x); } ];
			 main { x = 1; cambia(2); print("global", x); } end`, "",
			"local 200\nglobal 1\n"},
		{"TR-12", "temporales del llamador no se pierden en la llamada",
			`program p; var a : int;
			 int doble(n : int) [ { doble = n * 2 + 0; } ];
			 main { a = 3 * 4 + doble(5) * 10 - 2; print(a); } end`, "",
			"110\n"},
		{"TR-13", "read de int y float",
			`program p; var n : int; x : float;
			 main { read(n); read(x); print(n + x); } end`, "4 2.5",
			"6.5\n"},
		{"TR-14", "float = int y float con decimales",
			`program p; var i : int; f : float;
			 main { i = 3; f = i; print(f, f / 2, -f); } end`, "",
			"3.0 1.5 -3.0\n"},
		{"TR-15", "función float que usa una global",
			`program p; var base : float;
			 float area(h : float) [ { area = base * h / 2; } ];
			 main { base = 4; print(area(3.0)); } end`, "",
			"6.0\n"},
	}
	for _, c := range casos {
		t.Run(c.id+"_"+c.desc, func(t *testing.T) {
			got, err := correr(t, c.src, c.entrada)
			if err != nil {
				t.Fatalf("error de ejecución: %v", err)
			}
			if got != c.salida {
				t.Errorf("\nsalida:   %q\nesperada: %q", got, c.salida)
			}
		})
	}
}

// TR-16..19: errores en tiempo de ejecución.
func TestErroresEjecucion(t *testing.T) {
	casos := []struct {
		id, desc, src, entrada, texto string
	}{
		{"TR-16", "división entre cero", "program p; var a : int; main { a = 0; print(5 / a); } end", "", "división entre cero"},
		{"TR-17", "read con dato de otro tipo", "program p; var a : int; main { read(a); } end", "hola", `se esperaba un int y se leyó "hola"`},
		{"TR-18", "read sin datos", "program p; var a : int; main { read(a); } end", "", "no hay más datos de entrada"},
		{"TR-19", "recursión infinita", "program p; void f() [ { f(); } ]; main { f(); } end", "", "desbordamiento de pila"},
	}
	for _, c := range casos {
		t.Run(c.id+"_"+c.desc, func(t *testing.T) {
			_, err := correr(t, c.src, c.entrada)
			if err == nil || !strings.Contains(err.Error(), c.texto) {
				t.Fatalf("se esperaba un error con %q, se obtuvo %v", c.texto, err)
			}
			t.Logf("%v", err)
		})
	}
}

// TR-20: todos los programas de testdata/valid y testdata/cuadruplos se ejecutan sin error.
func TestProgramasDePrueba(t *testing.T) {
	archivos, _ := filepath.Glob("../testdata/valid/*.bd")
	mas, _ := filepath.Glob("../testdata/cuadruplos/*.bd")
	for _, f := range append(archivos, mas...) {
		t.Run(filepath.Base(f), func(t *testing.T) {
			src, _ := os.ReadFile(f)
			if _, err := correr(t, string(src), "5 3"); err != nil {
				t.Errorf("%v", err)
			}
		})
	}
}

// TR-21: traducción de direcciones virtuales a segmento e índice.
func TestTraducir(t *testing.T) {
	casos := []struct{ dir, seg, idx int }{
		{1000, 1, 0}, {1002, 1, 2}, {2001, 2, 1}, {3000, 3, 0}, {4005, 4, 5},
		{5003, 5, 3}, {6000, 6, 0}, {7010, 7, 10}, {8001, 8, 1}, {9999, 9, 999},
	}
	for _, c := range casos {
		if s, i := vm.Traducir(c.dir); s != c.seg || i != c.idx {
			t.Errorf("Traducir(%d) = (%d, %d), se esperaba (%d, %d)", c.dir, s, i, c.seg, c.idx)
		}
	}
}

// TR-22: programa final de demostración (testdata/final/demo.bd) con dos entradas distintas.
func TestDemoFinal(t *testing.T) {
	src, err := os.ReadFile("../testdata/final/demo.bd")
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct{ entrada, salida string }{
		{"5", "Dame un numero:\n5 ! = 120\n5 x 1 = 5\n5 x 2 = 10\n5 x 3 = 15\nSuma de 1 a 5 = 15 Promedio: 3.0\nLa suma es mayor que 10\n"},
		{"3", "Dame un numero:\n3 ! = 6\n3 x 1 = 3\n3 x 2 = 6\n3 x 3 = 9\nSuma de 1 a 3 = 6 Promedio: 2.0\nLa suma no pasa de 10\n"},
	}
	for _, c := range casos {
		t.Run("entrada_"+c.entrada, func(t *testing.T) {
			got, err := correr(t, string(src), c.entrada)
			if err != nil {
				t.Fatalf("error de ejecución: %v", err)
			}
			if got != c.salida {
				t.Errorf("\nsalida:   %q\nesperada: %q", got, c.salida)
			}
		})
	}
}

// TR-23: testdata/final/error_ejecucion.bd funciona con 10 y 2, y se detiene con 10 y 0.
func TestErrorEjecucionFinal(t *testing.T) {
	src, err := os.ReadFile("../testdata/final/error_ejecucion.bd")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := correr(t, string(src), "10 2"); err != nil || got != "Dame dos numeros:\na / b = 5\n" {
		t.Errorf("con 10 y 2: salida %q, error %v", got, err)
	}
	got, err := correr(t, string(src), "10 0")
	if err == nil || !strings.Contains(err.Error(), "cuádruplo 7: división entre cero") {
		t.Fatalf("se esperaba división entre cero en el cuádruplo 7, se obtuvo %v", err)
	}
	if got != "Dame dos numeros:\na / b =\n" {
		t.Errorf("el renglón a medias debe cerrarse antes del error: %q", got)
	}
}

// TR-24: factorial recursivo e iterativo (testdata/final/factorial.bd).
func TestFactorialFinal(t *testing.T) {
	src, err := os.ReadFile("../testdata/final/factorial.bd")
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct{ entrada, salida string }{
		{"3", "Factorial de que numero?\nRecursivo: 6\nIterativo: 6\n0 ! = 1\n1 ! = 1\n2 ! = 2\n3 ! = 6\n"},
		{"0", "Factorial de que numero?\nRecursivo: 1\nIterativo: 1\n0 ! = 1\n"},
		{"-3", "Factorial de que numero?\nEl numero debe ser positivo\n"},
	}
	for _, c := range casos {
		t.Run("entrada_"+c.entrada, func(t *testing.T) {
			got, err := correr(t, string(src), c.entrada)
			if err != nil || got != c.salida {
				t.Errorf("\nsalida:   %q (error %v)\nesperada: %q", got, err, c.salida)
			}
		})
	}
	t.Run("entrada_10", func(t *testing.T) { // 10! = 3628800 por los dos caminos
		got, err := correr(t, string(src), "10")
		if err != nil || !strings.Contains(got, "Recursivo: 3628800\nIterativo: 3628800\n") {
			t.Errorf("salida %q, error %v", got, err)
		}
	})
}

// TR-25: fibonacci recursivo e iterativo (testdata/final/fibonacci.bd).
func TestFibonacciFinal(t *testing.T) {
	src, err := os.ReadFile("../testdata/final/fibonacci.bd")
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct{ entrada, salida string }{
		{"6", "Hasta que termino de Fibonacci?\nfib 0 = 0\nfib 1 = 1\nfib 2 = 1\nfib 3 = 2\nfib 4 = 3\nfib 5 = 5\nfib 6 = 8\nRecursivo: 8 Iterativo: 8\n"},
		{"0", "Hasta que termino de Fibonacci?\nfib 0 = 0\nRecursivo: 0 Iterativo: 0\n"},
	}
	for _, c := range casos {
		t.Run("entrada_"+c.entrada, func(t *testing.T) {
			got, err := correr(t, string(src), c.entrada)
			if err != nil || got != c.salida {
				t.Errorf("\nsalida:   %q (error %v)\nesperada: %q", got, err, c.salida)
			}
		})
	}
	t.Run("entrada_20", func(t *testing.T) { // fib(20) = 6765 por los dos caminos
		got, err := correr(t, string(src), "20")
		if err != nil || !strings.HasSuffix(got, "fib 20 = 6765\nRecursivo: 6765 Iterativo: 6765\n") {
			t.Errorf("salida %q, error %v", got, err)
		}
	})
}
