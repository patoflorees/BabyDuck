// Package compiler une el scanner y parser generados por ANTLR con el
// análisis semántico.
//
//	Tokenize(src) - tokens + errores léxicos
//	Parse(src)    - árbol + errores léxicos y sintácticos
//	Compilar(src) - Parse + análisis semántico
package compiler

import (
	"fmt"
	"strings"

	"babyduck/parser"
	"babyduck/semantica"

	"github.com/antlr4-go/antlr/v4"
)

const (
	FaseLexica     = "léxico"
	FaseSintactica = "sintáctico"
	FaseSemantica  = "semántico"
)

// Diagnostic es un error con su fase y posición.
type Diagnostic struct {
	Fase    string
	Linea   int
	Columna int
	Mensaje string
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("Error %s [%d:%d]: %s", d.Fase, d.Linea, d.Columna, d.Mensaje)
}

type Token struct {
	Tipo    string // ID, CTE_INT, WHILE, ...
	Lexema  string
	Linea   int
	Columna int
}

func (t Token) String() string {
	return fmt.Sprintf("%4d:%-3d %-11s %q", t.Linea, t.Columna, t.Tipo, t.Lexema)
}

type Result struct {
	Tree        parser.IProgramaContext
	Parser      *parser.BabyDuckParser
	Diagnostics []Diagnostic
	Dir         *semantica.DirectorioFunciones
	Cuads       *semantica.FilaCuadruplos
	Ctes        *semantica.TablaConstantes
}

func (r Result) OK() bool { return len(r.Diagnostics) == 0 }

// errorCollector junta los errores de ANTLR en una lista en vez de imprimirlos.

type errorCollector struct {
	*antlr.DefaultErrorListener
	fase  string
	diags *[]Diagnostic
}

func (e *errorCollector) SyntaxError(_ antlr.Recognizer, _ interface{}, line, column int, msg string, _ antlr.RecognitionException) {
	*e.diags = append(*e.diags, Diagnostic{
		Fase:    e.fase,
		Linea:   line,
		Columna: column + 1,
		Mensaje: traducir(msg),
	})
}

// traducir pasa los mensajes de ANTLR a español.
func traducir(msg string) string {
	r := strings.NewReplacer(
		"token recognition error at: ", "carácter no reconocido: ",
		"mismatched input", "entrada inesperada",
		"extraneous input", "entrada sobrante",
		"no viable alternative at input", "no hay alternativa válida para",
		"missing", "falta",
		" expecting ", " se esperaba ",
		" at ", " antes de ",
		"<EOF>", "fin de archivo",
		"\r", "\\r",
		"\n", "\\n",
	)
	return r.Replace(msg)
}

func newLexer(src string, diags *[]Diagnostic) *parser.BabyDuckLexer {
	lx := parser.NewBabyDuckLexer(antlr.NewInputStream(src))
	lx.RemoveErrorListeners()
	lx.AddErrorListener(&errorCollector{antlr.NewDefaultErrorListener(), FaseLexica, diags})
	return lx
}

// Tokenize - solo el scanner.
func Tokenize(src string) ([]Token, []Diagnostic) {
	var diags []Diagnostic
	lx := newLexer(src, &diags)
	var toks []Token
	for {
		t := lx.NextToken()
		if t.GetTokenType() == antlr.TokenEOF {
			break
		}
		toks = append(toks, Token{
			Tipo:    TokenName(t.GetTokenType()),
			Lexema:  t.GetText(),
			Linea:   t.GetLine(),
			Columna: t.GetColumn() + 1,
		})
	}
	return toks, diags
}

func TokenName(tipo int) string {
	names := parser.BabyDuckLexerLexerStaticData.SymbolicNames
	if tipo > 0 && tipo < len(names) && names[tipo] != "" {
		return names[tipo]
	}
	return fmt.Sprintf("T%d", tipo)
}

// Parse - scanner y parser.
func Parse(src string) Result {
	var diags []Diagnostic
	lx := newLexer(src, &diags)
	ps := parser.NewBabyDuckParser(antlr.NewCommonTokenStream(lx, antlr.TokenDefaultChannel))
	ps.RemoveErrorListeners()
	ps.AddErrorListener(&errorCollector{antlr.NewDefaultErrorListener(), FaseSintactica, &diags})
	tree := ps.Programa()
	return Result{Tree: tree, Parser: ps, Diagnostics: diags}
}

// Compilar - Parse OK - análisis semántico.
func Compilar(src string) Result {
	r := Parse(src)
	if !r.OK() {
		return r // Si hay errores de sintaxis el árbol está incompleto
	}
	a := semantica.Analizar(r.Tree)
	r.Dir = a.Dir
	r.Cuads = a.Fila
	r.Ctes = a.Ctes
	for _, e := range a.Errores {
		r.Diagnostics = append(r.Diagnostics, Diagnostic{
			Fase: FaseSemantica, Linea: e.Linea, Columna: e.Columna, Mensaje: e.Mensaje,
		})
	}
	return r
}

// TreeString imprime el árbol de derivación (opción -tree).
func TreeString(r Result) string {
	var b strings.Builder
	var walk func(t antlr.Tree, depth int)
	walk = func(t antlr.Tree, depth int) {
		pad := strings.Repeat("  ", depth)
		switch n := t.(type) {
		case antlr.RuleContext:
			b.WriteString(pad + r.Parser.GetRuleNames()[n.GetRuleIndex()] + "\n")
		case antlr.TerminalNode:
			b.WriteString(fmt.Sprintf("%s%s %q\n", pad, TokenName(n.GetSymbol().GetTokenType()), n.GetText()))
		}
		for i := 0; i < t.GetChildCount(); i++ {
			walk(t.GetChild(i), depth+1)
		}
	}
	walk(r.Tree, 0)
	return b.String()
}
