package compiler

import (
	"strings"
	"testing"

	"babyduck/semantica"
)

// TV-## válidos, TX-## con error.
func TestSemantica(t *testing.T) {
	casos := []struct {
		id    string
		desc  string
		src   string
		linea int    // 0 = válido
		texto string // mensaje de error
	}{
		// --- Programas válidos ---
		{"TV-01", "variables globales distintas",
			"program p;\nvar a, b : int; c : float;\nmain { a = b; c = a; }\nend", 0, ""},
		{"TV-02", "local con el mismo nombre que una global (se permite)",
			"program p;\nvar x : int;\nvoid f() [ var x : float; { x = 1.5; } ];\nmain { x = 1; f(); }\nend", 0, ""},
		{"TV-03", "mismo nombre de variable en dos funciones distintas",
			"program p;\nvoid f(a : int) [ { a = 1; } ];\nvoid g(a : int) [ { a = 2; } ];\nmain { f(1); g(2); }\nend", 0, ""},
		{"TV-04", "función usa una variable global",
			"program p;\nvar total : int;\nvoid f() [ { total = total + 1; } ];\nmain { f(); }\nend", 0, ""},
		{"TV-05", "llamada recursiva (la función ya está registrada)",
			"program p;\nvoid f(n : int) [ { if (n > 0) f(n - 1);; } ];\nmain { f(3); }\nend", 0, ""},
		{"TV-06", "parámetro usado dentro de la función",
			"program p;\nint doble(n : int) [ var r : int; { r = n * 2; } ];\nmain { }\nend", 0, ""},

		// --- Errores: doble declaración ---
		{"TX-01", "variable global doblemente declarada (mismo var)",
			"program p;\nvar a, a : int;\nmain { }\nend", 2, "'a' ya fue declarada en el ámbito global"},
		{"TX-02", "variable global doblemente declarada (otro tipo)",
			"program p;\nvar a : int;\n    a : float;\nmain { }\nend", 3, "'a' ya fue declarada"},
		{"TX-03", "variable local doblemente declarada",
			"program p;\nvoid f() [ var b : int;\n b : int; { } ];\nmain { }\nend", 3, "en la función 'f'"},
		{"TX-04", "parámetro repetido",
			"program p;\nvoid f(a : int, a : float) [ { } ];\nmain { }\nend", 2, "'a' ya fue declarada en la función 'f'"},
		{"TX-05", "variable local con el nombre de un parámetro",
			"program p;\nvoid f(a : int) [\n var a : int; { } ];\nmain { }\nend", 3, "'a' ya fue declarada en la función 'f'"},
		{"TX-06", "función doblemente declarada",
			"program p;\nvoid f() [ { } ];\nint f() [ { } ];\nmain { }\nend", 3, "la función 'f' ya fue declarada"},
		{"TX-07", "función con el mismo nombre que el programa",
			"program p;\nvoid p() [ { } ];\nmain { }\nend", 2, "la función 'p' ya fue declarada"},

		// --- Errores: uso de algo no declarado ---
		{"TX-08", "asignación a variable no declarada",
			"program p;\nmain {\n z = 1; }\nend", 3, "'z' no está declarada"},
		{"TX-09", "variable no declarada dentro de una expresión",
			"program p;\nvar a : int;\nmain {\n a = b + 1; }\nend", 4, "'b' no está declarada"},
		{"TX-10", "read de variable no declarada",
			"program p;\nmain {\n read(q); }\nend", 3, "'q' no está declarada"},
		{"TX-11", "usar en main una variable local de otra función",
			"program p;\nvar a : int;\nvoid f() [ var loc : int; { } ];\nmain {\n a = loc; }\nend", 5, "'loc' no está declarada"},
		{"TX-12", "llamada a función no declarada",
			"program p;\nmain {\n g(); }\nend", 3, "la función 'g' no está declarada"},
		{"TX-13", "llamada a una función declarada después",
			"program p;\nvoid f() [ {\n g(); } ];\nvoid g() [ { } ];\nmain { }\nend", 3, "la función 'g' no está declarada"},
		{"TX-14", "usar el nombre del programa como función",
			"program p;\nmain {\n p(); }\nend", 3, "la función 'p' no está declarada"},
	}

	for _, c := range casos {
		t.Run(c.id+"_"+c.desc, func(t *testing.T) {
			r := Compilar(c.src)
			if c.linea == 0 {
				if !r.OK() {
					t.Fatalf("se esperaba válido, hubo errores: %v", r.Diagnostics)
				}
				return
			}
			if r.OK() {
				t.Fatalf("se esperaba un error semántico y el programa fue aceptado")
			}
			d := r.Diagnostics[0]
			if d.Fase != FaseSemantica || d.Linea != c.linea || !strings.Contains(d.Mensaje, c.texto) {
				t.Errorf("obtenido: %v\nesperado: error semántico en línea %d que contenga %q", d, c.linea, c.texto)
			}
			t.Logf("diagnóstico: %v", d)
		})
	}
}

// TD-01: el directorio y las tablas quedan con el contenido correcto.
func TestDirectorioContenido(t *testing.T) {
	src := `program demo;
var a, b : int;
    c : float;
float prom(x : float, y : float) [
    var s : float;
    { s = x + y; }
];
void hola() [ { } ];
main { }
end`
	r := Compilar(src)
	if !r.OK() {
		t.Fatalf("errores: %v", r.Diagnostics)
	}

	// Orden y tipo de las funciones en el directorio.
	var got []string
	for _, f := range r.Dir.Lista() {
		got = append(got, f.Nombre+":"+string(f.Tipo))
	}
	if want := "demo:programa prom:float hola:void"; strings.Join(got, " ") != want {
		t.Errorf("directorio = %q, se esperaba %q", strings.Join(got, " "), want)
	}

	// Tabla global.
	demo, _ := r.Dir.Buscar("demo")
	if v, ok := demo.Variables.Buscar("c"); !ok || v.Tipo != semantica.Float {
		t.Errorf("la global 'c' debería ser float")
	}
	if n := len(demo.Variables.Lista()); n != 3 {
		t.Errorf("la tabla global tiene %d variables, se esperaban 3", n)
	}

	// Tabla y parámetros de prom.
	prom, _ := r.Dir.Buscar("prom")
	if len(prom.Parametros) != 2 || prom.Parametros[0].Nombre != "x" || prom.Parametros[1].Nombre != "y" {
		t.Errorf("parámetros de prom incorrectos")
	}
	if _, ok := prom.Variables.Buscar("s"); !ok {
		t.Errorf("falta la local 's' en prom")
	}
	if _, ok := prom.Variables.Buscar("a"); ok {
		t.Errorf("la global 'a' no debe estar en la tabla de prom")
	}
}

// TC-##: consultas al cubo semántico.
func TestCuboSemantico(t *testing.T) {
	I, F := semantica.Int, semantica.Float
	casos := []struct {
		id       string
		izq      semantica.Tipo
		op       string
		der      semantica.Tipo
		esperado semantica.Tipo // "" = error
	}{
		{"TC-01", I, "+", I, I},
		{"TC-02", I, "+", F, F},
		{"TC-03", F, "*", I, F},
		{"TC-04", I, "/", I, I},
		{"TC-05", F, "-", F, F},
		{"TC-06", I, "<", F, I},
		{"TC-07", F, "!=", F, I},
		{"TC-08", I, "=", I, I},
		{"TC-09", F, "=", I, F},
		{"TC-10", I, "=", F, ""},
		{"TC-11", I, "+", semantica.Void, ""},
		{"TC-12", I, "==", I, ""}, // operador que no existe en BabyDuck
	}
	for _, c := range casos {
		t.Run(c.id, func(t *testing.T) {
			got, ok := semantica.ResultadoCubo(c.izq, c.op, c.der)
			if c.esperado == "" {
				if ok {
					t.Errorf("%s %s %s debería ser error, dio %s", c.izq, c.op, c.der, got)
				}
				return
			}
			if !ok || got != c.esperado {
				t.Errorf("%s %s %s = %s, se esperaba %s", c.izq, c.op, c.der, got, c.esperado)
			}
		})
	}
}
