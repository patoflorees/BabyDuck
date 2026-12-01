package semantica

import (
	"testing"

	"babyduck/parser"

	"github.com/antlr4-go/antlr/v4"
)

// TP-01: la pila saca primero lo último que entró (LIFO).
func TestPila(t *testing.T) {
	var p Pila[string]
	p.Push("a")
	p.Push("b")
	p.Push("c")
	if top, _ := p.Top(); top != "c" || p.Len() != 3 {
		t.Fatalf("Top = %q, Len = %d", top, p.Len())
	}
	for _, esperado := range []string{"c", "b", "a"} {
		if x := p.Pop(); x != esperado {
			t.Errorf("Pop = %q, se esperaba %q", x, esperado)
		}
	}
	if !p.Vacia() {
		t.Errorf("la pila debería estar vacía")
	}
	if _, ok := p.Top(); ok {
		t.Errorf("Top de una pila vacía debe regresar false")
	}
}

// TP-02: la fila conserva el orden (FIFO) y permite llenar saltos pendientes.
func TestFila(t *testing.T) {
	f := &FilaCuadruplos{}
	f.Agregar(Cuadruplo{Op: "+", Izq: Operando{1000, "a"}, Der: Operando{1001, "b"}, Res: Operando{5000, "t1"}})
	f.Agregar(Cuadruplo{Op: "GOTOF", Izq: Operando{5000, "t1"}, Der: nada, Res: nada})
	if f.Len() != 2 || f.Siguiente() != 3 {
		t.Fatalf("Len = %d, Siguiente = %d", f.Len(), f.Siguiente())
	}
	f.Llenar(2, 7)
	if got := f.Lista()[0].String(); got != "(+, 1000, 1001, 5000)" {
		t.Errorf("String = %s", got)
	}
	if got := f.Lista()[0].Legible(); got != "(+, a, b, t1)" {
		t.Errorf("Legible = %s", got)
	}
	if got := f.Lista()[1].String(); got != "(GOTOF, 5000, _, 7)" {
		t.Errorf("salto lleno = %s", got)
	}
}

// TM-01: la memoria asigna direcciones seguidas por segmento y detecta cuando se llena.
func TestMemoria(t *testing.T) {
	m := NuevaMemoria()
	for i, esperada := range []int{3000, 3001, 3002} {
		if d, ok := m.Asignar(LocalInt); !ok || d != esperada {
			t.Errorf("asignación %d = %d, se esperaba %d", i, d, esperada)
		}
	}
	if d, _ := m.Asignar(LocalFloat); d != 4000 {
		t.Errorf("primer local float = %d", d)
	}
	if m.Usadas(LocalInt) != 3 {
		t.Errorf("Usadas = %d", m.Usadas(LocalInt))
	}
	m.Reiniciar(LocalInt)
	if d, _ := m.Asignar(LocalInt); d != 3000 {
		t.Errorf("después de Reiniciar = %d", d)
	}
	for i := 0; i < TamSegmento-1; i++ {
		m.Asignar(CteInt)
	}
	if _, ok := m.Asignar(CteInt); !ok {
		t.Errorf("la casilla 1000 del segmento debe caber")
	}
	if _, ok := m.Asignar(CteInt); ok {
		t.Errorf("el segmento lleno debe regresar false")
	}
}

// TP-03: al terminar de traducir un programa, todas las pilas quedan vacías.
func TestPilasVaciasAlFinal(t *testing.T) {
	src := `program p;
var a, b, c : int; f : float;
int g(x : int) [ { g = x + 1; } ];
main {
    a = (b + c) * -a / (b - 1);
    f = a * 2.5 + g(b * (c + 1)) - 3;
    print("r", a > b, (a + b) != c);
    read(c);
    if (a < b) a = 1;;
    while (a * 2 < 10) do [ if (a > g(a)) a = 1; else a = g(g(a) + 1);; a = a + 1; ];
}
end`
	lexer := parser.NewBabyDuckLexer(antlr.NewInputStream(src))
	p := parser.NewBabyDuckParser(antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel))
	a := Analizar(p.Programa())
	if len(a.Errores) > 0 {
		t.Fatalf("errores: %v", a.Errores)
	}
	if !a.POper.Vacia() || !a.PilaO.Vacia() || !a.PTipos.Vacia() || !a.PSaltos.Vacia() || !a.PLlamadas.Vacia() {
		t.Errorf("pilas no vacías: POper=%d PilaO=%d PTipos=%d PSaltos=%d PLlamadas=%d",
			a.POper.Len(), a.PilaO.Len(), a.PTipos.Len(), a.PSaltos.Len(), a.PLlamadas.Len())
	}
}
