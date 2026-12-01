package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// envolver mete estatutos en un programa mínimo con a, b, c (int) y f (float).
func envolver(stmts string) string {
	return "program t;\nvar a, b, c : int; f : float;\nmain {\n" + stmts + "\n}\nend\n"
}

// TS-## válidos, TE-## con error.
func TestParser(t *testing.T) {
	casos := []struct {
		id    string
		desc  string
		src   string
		ok    bool
		linea int // línea de error (solo si ok == false)
	}{
		// --- Estructura del programa ---
		{"TS-01", "programa mínimo sin vars ni funcs", "program p; main { } end", true, 0},
		{"TS-02", "varias declaraciones en un solo var", "program p; var a, b : int; c : float; d : int; main { } end", true, 0},
		{"TS-03", "función void sin parámetros ni vars", "program p; void f() [ { } ]; main { f(); } end", true, 0},
		{"TS-04", "función tipada con parámetros y vars locales",
			"program p; int f(x : int, y : float) [ var r : int; { r = x; } ]; main { a = f(1, 2.0); } end", true, 0},
		{"TS-05", "varias funciones de distinto tipo",
			"program p; void a() [ { } ]; int b() [ { } ]; float c() [ { } ]; main { } end", true, 0},

		// --- Estatutos ---
		{"TS-06", "asignación con precedencia", envolver("a = b + c * 2 - (a / 3);"), true, 0},
		{"TS-07", "if sin else", envolver("if (a > b) print(a);;"), true, 0},
		{"TS-08", "if con else y bloques []", envolver("if (a != b) [ a = 1; b = 2; ] else [ c = 3; ];"), true, 0},
		{"TS-09", "while con un estatuto simple", envolver("while (a < 10) do a = a + 1;;"), true, 0},
		{"TS-10", "while con bloque", envolver("while (a < 10) do [ print(a); a = a + 1; ];"), true, 0},
		{"TS-11", "ciclos y condiciones anidados",
			envolver("while (a < 3) do [ if (a > 1) [ while (b < 2) do b = b + 1;; ]; a = a + 1; ];"), true, 0},
		{"TS-12", "print con strings y expresiones", envolver(`print("a =", a, "suma", a + b * 2);`), true, 0},
		{"TS-13", "read", envolver("read(a);"), true, 0},
		{"TS-14", "llamada como estatuto, sin y con argumentos", envolver("g(); g(a, b + 1, 2.5);"), true, 0},
		{"TS-15", "bloque vacío y bloques anidados", envolver("[ ] [ [ a = 1; ] ]"), true, 0},
		{"TS-16", "if anidado (sin ambigüedad del else gracias al ';')",
			envolver("if (a > 0) if (b > 0) print(1); else print(2);; ;"), true, 0},

		// --- Expresiones ---
		{"TS-17", "signo unario en id y constantes", envolver("a = -b + +3 - -c;"), true, 0},
		{"TS-18", "llamada a función dentro de expresión", envolver("a = g(1) * 2 + g(g(b), -c);"), true, 0},
		{"TS-19", "relacional entre expresiones aritméticas", envolver("if ((a + 1) * 2 != b / 3 - 1) a = 0;;"), true, 0},
		{"TS-20", "paréntesis anidados", envolver("f = ((((a))));"), true, 0},

		// --- Errores sintácticos ---
		{"TE-01", "falta ';' al final de asignación", envolver("a = 1\nb = 2;"), false, 5},
		{"TE-02", "falta 'end'", "program p; main { }", false, 1},
		{"TE-03", "falta 'program'", "p; main { } end", false, 1},
		{"TE-04", "var después de funciones", "program p; void f() [ { } ]; var x : int; main { } end", false, 1},
		{"TE-05", "while sin 'do'", envolver("while (a < 1) a = 2;;"), false, 4},
		{"TE-06", "if sin paréntesis", envolver("if a > b print(a);;"), false, 4},
		{"TE-07", "dos operadores relacionales seguidos (a < b < c)", envolver("if (a < b < c) a = 1;;"), false, 4},
		{"TE-08", "signo antes de paréntesis no permitido: -(a)", envolver("a = -(b + 1);"), false, 4},
		{"TE-09", "operador relacional '==' no existe", envolver("if (a == b) a = 1;;"), false, 4},
		{"TE-10", "asignación a una constante", envolver("3 = a;"), false, 4},
		{"TE-11", "print vacío", envolver("print();"), false, 4},
		{"TE-12", "read de una expresión", envolver("read(a + 1);"), false, 4},
		{"TE-13", "declaración sin tipo", "program p; var a; main { } end", false, 1},
		{"TE-14", "tipo inexistente (string)", "program p; var a : string; main { } end", false, 1},
		{"TE-15", "función con cuerpo { } en vez de [ ]", "program p; void f() { }; main { } end", false, 1},
		{"TE-16", "función sin ';' final", "program p; void f() [ { } ] main { } end", false, 1},
		{"TE-17", "parámetro sin tipo", "program p; void f(x) [ { } ]; main { } end", false, 1},
		{"TE-18", "bloque [] seguido de ';' extra", envolver("[ a = 1; ];"), false, 4},
		{"TE-19", "else sin if", envolver("else a = 1;"), false, 4},
		{"TE-20", "estatuto fuera de main", "program p; a = 1; main { } end", false, 1},
		{"TE-21", "código después de 'end'", "program p; main { } end x = 1;", false, 1},
		{"TE-22", "error léxico dentro del programa (carácter '$')", envolver("a = $ 1;"), false, 4},
	}

	for _, c := range casos {
		t.Run(c.id+"_"+c.desc, func(t *testing.T) {
			r := Parse(c.src)
			if c.ok && !r.OK() {
				t.Fatalf("se esperaba programa válido, hubo errores: %v", r.Diagnostics)
			}
			if !c.ok {
				if r.OK() {
					t.Fatalf("se esperaba error, el programa fue aceptado")
				}
				if got := r.Diagnostics[0].Linea; got != c.linea {
					t.Errorf("primer error en línea %d, se esperaba %d (%v)", got, c.linea, r.Diagnostics[0])
				}
				t.Logf("diagnóstico: %v", r.Diagnostics[0])
			}
		})
	}
}

// TI-##: testdata/valid y testdata/cuadruplos se aceptan; testdata/invalid se rechaza.
func TestProgramasCompletos(t *testing.T) {
	for _, dir := range []string{"valid", "cuadruplos", "final", "invalid"} {
		files, _ := filepath.Glob(filepath.Join("..", "testdata", dir, "*.bd"))
		if len(files) == 0 {
			t.Fatalf("no hay archivos en testdata/%s", dir)
		}
		for _, f := range files {
			name := "TI-" + dir + "_" + strings.TrimSuffix(filepath.Base(f), ".bd")
			t.Run(name, func(t *testing.T) {
				src, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				r := Compilar(string(src))
				if dir != "invalid" && !r.OK() {
					t.Errorf("se esperaba válido: %v", r.Diagnostics)
				}
				if dir == "invalid" {
					if r.OK() {
						t.Errorf("se esperaba error y fue aceptado")
					} else {
						t.Logf("diagnóstico: %v", r.Diagnostics[0])
					}
				}
			})
		}
	}
}
