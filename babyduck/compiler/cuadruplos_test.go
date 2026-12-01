package compiler

import (
	"fmt"
	"strings"
	"testing"

	"babyduck/semantica"
)

// conVars mete estatutos en un programa con a, b, c, d (int), f, g (float),
// una función int "dos" y una función void "nada".
func conVars(stmts string) string {
	return "program q;\nvar a, b, c, d : int; f, g : float;\n" +
		"int dos(x : int) [ { } ];\nvoid nada() [ { } ];\n" +
		"main {\n" + stmts + "\n}\nend\n"
}

// cuadsDeMain regresa, con nombres, los cuádruplos de main (sin el END).
// En conVars: 1 = GOTO main, 2 = ENDFUNC de dos, 3 = ENDFUNC de nada, main empieza en 4.
func cuadsDeMain(r Result) []string {
	prog := r.Dir.Lista()[0]
	todos := r.Cuads.Lista()
	var out []string
	for _, q := range todos[prog.Inicio-1 : len(todos)-1] {
		out = append(out, q.Legible())
	}
	return out
}

// TQ-##: cuádruplos esperados de main ordenados.
func TestCuadruplos(t *testing.T) {
	casos := []struct {
		id, desc, src string
		esperado      []string
	}{
		{"TQ-01", "precedencia: * antes que +", "a = b + c * d;",
			[]string{"(*, c, d, t1)", "(+, b, t1, t2)", "(=, t2, _, a)"}},
		{"TQ-02", "asociatividad izquierda", "a = b - c - d;",
			[]string{"(-, b, c, t1)", "(-, t1, d, t2)", "(=, t2, _, a)"}},
		{"TQ-03", "paréntesis cambian el orden", "a = (b + c) * d;",
			[]string{"(+, b, c, t1)", "(*, t1, d, t2)", "(=, t2, _, a)"}},
		{"TQ-04", "paréntesis anidados", "a = b / (c - (d + 1));",
			[]string{"(+, d, 1, t1)", "(-, c, t1, t2)", "(/, b, t2, t3)", "(=, t3, _, a)"}},
		{"TQ-05", "relacional después de los aritméticos", "a = b + 1 > c * 2;",
			[]string{"(+, b, 1, t1)", "(*, c, 2, t2)", "(>, t1, t2, t3)", "(=, t3, _, a)"}},
		{"TQ-06", "operador !=", "a = b != c;",
			[]string{"(!=, b, c, t1)", "(=, t1, _, a)"}},
		{"TQ-07", "signo menos en variable y constante", "a = -b + -3;",
			[]string{"(-, 0, b, t1)", "(+, t1, -3, t2)", "(=, t2, _, a)"}},
		{"TQ-08", "int con float", "f = a * 2.5;",
			[]string{"(*, a, 2.5, t1)", "(=, t1, _, f)"}},
		{"TQ-09", "asignación de constante", "a = 5;",
			[]string{"(=, 5, _, a)"}},
		{"TQ-10", "float = int", "f = a;",
			[]string{"(=, a, _, f)"}},
		{"TQ-11", "print con string y expresiones", `print("x =", a, a * 2);`,
			[]string{`(PRINT, _, _, "x =")`, "(PRINT, _, _, a)", "(*, a, 2, t1)", "(PRINT, _, _, t1)", "(PRINTLN, _, _, _)"}},
		{"TQ-12", "read", "read(a); read(f);",
			[]string{"(READ, _, _, a)", "(READ, _, _, f)"}},
		{"TQ-13", "temporales consecutivos entre estatutos", "a = b + c; d = a * b;",
			[]string{"(+, b, c, t1)", "(=, t1, _, a)", "(*, a, b, t2)", "(=, t2, _, d)"}},
		{"TQ-14", "llamada dentro de una expresión", "a = c * dos(b) + d;",
			[]string{"(ERA, _, _, dos)", "(PARAM, b, _, 1)", "(GOSUB, dos, _, 2)", "(=, dos, _, t1)",
				"(*, c, t1, t2)", "(+, t2, d, t3)", "(=, t3, _, a)"}},

		// Condiciones, ciclos y llamadas
		{"TQ-15", "if sin else", "if (a > b) c = 1;;",
			[]string{"(>, a, b, t1)", "(GOTOF, t1, _, 7)", "(=, 1, _, c)"}},
		{"TQ-16", "if con else", "if (a > b) c = 1; else c = 2;;",
			[]string{"(>, a, b, t1)", "(GOTOF, t1, _, 8)", "(=, 1, _, c)", "(GOTO, _, _, 9)", "(=, 2, _, c)"}},
		{"TQ-17", "while", "while (a < 10) do a = a + 1;;",
			[]string{"(<, a, 10, t1)", "(GOTOF, t1, _, 9)", "(+, a, 1, t2)", "(=, t2, _, a)", "(GOTO, _, _, 4)"}},
		{"TQ-18", "if dentro de while", "while (a < 10) do [ if (a > 5) b = b + 1;; a = a + 1; ];",
			[]string{"(<, a, 10, t1)", "(GOTOF, t1, _, 13)", "(>, a, 5, t2)", "(GOTOF, t2, _, 10)",
				"(+, b, 1, t3)", "(=, t3, _, b)", "(+, a, 1, t4)", "(=, t4, _, a)", "(GOTO, _, _, 4)"}},
		{"TQ-19", "llamadas como estatuto", "nada(); dos(a + 1);",
			[]string{"(ERA, _, _, nada)", "(GOSUB, nada, _, 3)",
				"(ERA, _, _, dos)", "(+, a, 1, t1)", "(PARAM, t1, _, 1)", "(GOSUB, dos, _, 2)"}},
		{"TQ-20", "llamada como argumento de otra llamada", "a = dos(dos(b));",
			[]string{"(ERA, _, _, dos)", "(ERA, _, _, dos)", "(PARAM, b, _, 1)", "(GOSUB, dos, _, 2)",
				"(=, dos, _, t1)", "(PARAM, t1, _, 1)", "(GOSUB, dos, _, 2)", "(=, dos, _, t2)", "(=, t2, _, a)"}},
	}

	for _, c := range casos {
		t.Run(c.id+"_"+c.desc, func(t *testing.T) {
			r := Compilar(conVars(c.src))
			if !r.OK() {
				t.Fatalf("errores: %v", r.Diagnostics)
			}
			got := cuadsDeMain(r)
			if strings.Join(got, " ") != strings.Join(c.esperado, " ") {
				t.Errorf("\nobtenido: %v\nesperado: %v", got, c.esperado)
			}
		})
	}
}

// TT-##: errores de tipos detectados con el cubo semántico.
func TestErroresDeTipos(t *testing.T) {
	casos := []struct {
		id, desc, src, texto string
	}{
		{"TT-01", "asignar float a int", "a = f;", "no se puede asignar un valor float a 'a' (int)"},
		{"TT-02", "expresión float asignada a int", "a = b * 1.5;", "no se puede asignar un valor float a 'a' (int)"},
		{"TT-03", "función void dentro de una expresión", "a = nada() + 1;", "la función 'nada' es void"},
		{"TF-01", "argumentos de más", "nada(1);", "la función 'nada' espera 0 argumentos y recibió 1"},
		{"TF-02", "argumentos de menos", "dos();", "la función 'dos' espera 1 argumentos y recibió 0"},
		{"TF-03", "argumento de tipo incorrecto", "dos(f);", "el argumento 1 de 'dos' debe ser int (es float)"},
		{"TF-04", "condición float en if", "if (f) a = 1;;", "la condición debe ser de tipo int (es float)"},
		{"TF-05", "condición float en while", "while (f * 2.0) do a = 1;;", "la condición debe ser de tipo int (es float)"},
		{"TF-06", "asignar al nombre de una función fuera de ella", "dos = 3;", "la variable 'dos' no está declarada"},
	}
	for _, c := range casos {
		t.Run(c.id+"_"+c.desc, func(t *testing.T) {
			r := Compilar(conVars(c.src))
			if r.OK() {
				t.Fatalf("se esperaba error de tipos")
			}
			if d := r.Diagnostics[0]; d.Fase != FaseSemantica || !strings.Contains(d.Mensaje, c.texto) {
				t.Errorf("obtenido %v, se esperaba que contuviera %q", d, c.texto)
			}
			t.Logf("diagnóstico: %v", r.Diagnostics[0])
		})
	}
}

// TD-02: direcciones virtuales de variables, constantes y temporales,
// cuádruplos completos con direcciones y recursos de cada función.
func TestDireccionesVirtuales(t *testing.T) {
	src := `program d;
var a, b : int; c : float;
float g(x : int, y : float) [ var z : int; w : float; { z = x + 1; g = y * 2.0; } ];
main { a = 5; c = g(a, 2.5); print("hola", b); }
end`
	r := Compilar(src)
	if !r.OK() {
		t.Fatalf("errores: %v", r.Diagnostics)
	}
	esperado := []string{
		"(GOTO, _, _, 7)",
		"(+, 3000, 7000, 5000)", "(=, 5000, _, 3001)",
		"(*, 4000, 8000, 6000)", "(=, 6000, _, 2001)",
		"(ENDFUNC, _, _, _)",
		"(=, 7001, _, 1000)",
		"(ERA, _, _, g)", "(PARAM, 1000, _, 1)", "(PARAM, 8001, _, 2)", "(GOSUB, g, _, 2)",
		"(=, 2001, _, 6000)", "(=, 6000, _, 2000)",
		"(PRINT, _, _, 9000)", "(PRINT, _, _, 1001)", "(PRINTLN, _, _, _)",
		"(END, _, _, _)",
	}
	var got []string
	for _, q := range r.Cuads.Lista() {
		got = append(got, q.String())
	}
	if strings.Join(got, " ") != strings.Join(esperado, " ") {
		t.Errorf("\nobtenido: %v\nesperado: %v", got, esperado)
	}

	g, _ := r.Dir.Buscar("g")
	if g.Inicio != 2 || g.DirRetorno != 2001 {
		t.Errorf("g: inicio %d, retorno %d", g.Inicio, g.DirRetorno)
	}
	if g.Recursos != (semantica.Recursos{Int: 2, Float: 2, TempInt: 1, TempFloat: 1}) {
		t.Errorf("recursos de g: %+v", g.Recursos)
	}
	prog := r.Dir.Lista()[0]
	if prog.Inicio != 7 || prog.Recursos != (semantica.Recursos{Int: 2, Float: 2, TempInt: 0, TempFloat: 1}) {
		t.Errorf("programa: inicio %d, recursos %+v", prog.Inicio, prog.Recursos)
	}
	var ctes []string
	for _, c := range r.Ctes.Lista() {
		ctes = append(ctes, fmt.Sprintf("%d=%s", c.Dir, c.Valor))
	}
	if got, want := strings.Join(ctes, " "), `7000=1 8000=2.0 7001=5 8001=2.5 9000="hola"`; got != want {
		t.Errorf("constantes = %s, se esperaba %s", got, want)
	}
}
