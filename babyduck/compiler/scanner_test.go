package compiler

import (
	"strings"
	"testing"
)

// TL-##: tokens esperados ordenados y número de errores léxicos.
func TestScanner(t *testing.T) {
	casos := []struct {
		id      string
		desc    string
		src     string
		tipos   string
		errores int
	}{
		{"TL-01", "palabras reservadas",
			"program main end var int float void print read if else while do",
			"PROGRAM MAIN END VAR INT FLOAT VOID PRINT READ IF ELSE WHILE DO", 0},
		{"TL-02", "identificadores válidos",
			"x _tmp contador2 A_b_9",
			"ID ID ID ID", 0},
		{"TL-03", "reservada como prefijo de identificador",
			"whilex doit int2 programa ends",
			"ID ID ID ID ID", 0},
		{"TL-04", "reservadas sensibles a mayúsculas",
			"While PROGRAM Int",
			"ID ID ID", 0},
		{"TL-05", "constantes enteras y flotantes",
			"0 42 3.14 0.5 100.0",
			"CTE_INT CTE_INT CTE_FLOAT CTE_FLOAT CTE_FLOAT", 0},
		{"TL-06", "flotante incompleto '3.' produce error en el punto",
			"3.",
			"CTE_INT", 1},
		{"TL-07", "flotante sin parte entera '.5' produce error en el punto",
			".5",
			"CTE_INT", 1},
		{"TL-08", "constante string",
			`"hola mundo" "" "con, comas; y (signos)"`,
			"CTE_STRING CTE_STRING CTE_STRING", 0},
		{"TL-09", "string sin cerrar es un solo error léxico",
			`"hola`,
			"", 1},
		{"TL-10", "operadores relacionales y aritméticos",
			"> < != = + - * /",
			"GT LT NE ASSIGN PLUS MINUS MULT DIV", 0},
		{"TL-11", "'!=' se reconoce como un solo token (lexema más largo)",
			"a!=b",
			"ID NE ID", 0},
		{"TL-12", "'==' no existe: son dos asignaciones",
			"==",
			"ASSIGN ASSIGN", 0},
		{"TL-13", "'!' solo es error léxico",
			"a ! b",
			"ID ID", 1},
		{"TL-14", "delimitadores",
			"; , : ( ) { } [ ]",
			"SEMI COMMA COLON LPAREN RPAREN LBRACE RBRACE LBRACKET RBRACKET", 0},
		{"TL-15", "espacios, tabs y saltos de línea se ignoran",
			"  x \t=\r\n\n 1 ;  ",
			"ID ASSIGN CTE_INT SEMI", 0},
		{"TL-16", "caracteres no válidos (@ # $ &)",
			"x @ y # z $ & w",
			"ID ID ID ID", 4},
		{"TL-17", "sin separadores: x=-3.5*y",
			"x=-3.5*y",
			"ID ASSIGN MINUS CTE_FLOAT MULT ID", 0},
		{"TL-18", "identificador no puede iniciar con dígito",
			"9abc",
			"CTE_INT ID", 0},
	}

	for _, c := range casos {
		t.Run(c.id+"_"+c.desc, func(t *testing.T) {
			toks, diags := Tokenize(c.src)
			var got []string
			for _, tk := range toks {
				got = append(got, tk.Tipo)
			}
			if strings.Join(got, " ") != c.tipos {
				t.Errorf("tokens:\n  obtenidos %v\n  esperados %v", strings.Join(got, " "), c.tipos)
			}
			if len(diags) != c.errores {
				t.Errorf("errores léxicos: obtenidos %d, esperados %d: %v", len(diags), c.errores, diags)
			}
		})
	}
}

// TL-19: líneas y columnas.
func TestScannerPosiciones(t *testing.T) {
	toks, _ := Tokenize("program p;\n  var x : int;")
	want := []struct {
		lex  string
		l, c int
	}{
		{"program", 1, 1}, {"p", 1, 9}, {";", 1, 10},
		{"var", 2, 3}, {"x", 2, 7}, {":", 2, 9}, {"int", 2, 11}, {";", 2, 14},
	}
	if len(toks) != len(want) {
		t.Fatalf("se esperaban %d tokens, hubo %d", len(want), len(toks))
	}
	for i, w := range want {
		if toks[i].Lexema != w.lex || toks[i].Linea != w.l || toks[i].Columna != w.c {
			t.Errorf("token %d: obtenido %q %d:%d, esperado %q %d:%d",
				i, toks[i].Lexema, toks[i].Linea, toks[i].Columna, w.lex, w.l, w.c)
		}
	}
}
