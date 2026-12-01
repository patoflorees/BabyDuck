package semantica

import (
	"babyduck/parser"

	"github.com/antlr4-go/antlr/v4"
)

// llamada en proceso: a qué función y cuántos argumentos van.
type llamada struct {
	f *Funcion // nil si la función no existe
	k int      // argumentos procesados
}

// PN8: id (  - la función debe existir; genera ERA.
func (a *Analizador) EnterLlamada(ctx *parser.LlamadaContext) {
	id := ctx.ID().GetSymbol()
	f, ok := a.Dir.Buscar(id.GetText())
	if !ok || f.Tipo == Programa {
		a.error(id, "la función '%s' no está declarada", id.GetText())
		f = nil
	} else {
		a.Fila.Agregar(Cuadruplo{Op: "ERA", Izq: nada, Der: nada, Res: etiqueta(f.Nombre)})
	}
	a.PLlamadas.Push(&llamada{f: f})
}

// PN29: después de cada argumento  - revisa su tipo y genera PARAM.
func (a *Analizador) ExitExpresion(ctx *parser.ExpresionContext) {
	if ctx.GetParent().(antlr.RuleContext).GetRuleIndex() != parser.BabyDuckParserRULE_llamada {
		return
	}
	arg, tipo := a.PilaO.Pop(), a.PTipos.Pop()
	ll, _ := a.PLlamadas.Top()
	ll.k++
	if ll.f == nil || ll.k > len(ll.f.Parametros) {
		return // el error de cantidad se reporta en PN30
	}
	p := ll.f.Parametros[ll.k-1]
	if _, ok := ResultadoCubo(p.Tipo, "=", tipo); !ok && tipo != tipoError {
		a.error(ctx.GetStart(), "el argumento %d de '%s' debe ser %s (es %s)", ll.k, ll.f.Nombre, p.Tipo, tipo)
	}
	a.Fila.Agregar(Cuadruplo{Op: "PARAM", Izq: arg, Der: nada, Res: num(ll.k)})
}

// PN30: )  - revisa la cantidad de argumentos y genera GOSUB. Si la llamada
// está dentro de una expresión, copia el valor de retorno a un temporal.
func (a *Analizador) ExitLlamada(ctx *parser.LlamadaContext) {
	ll := a.PLlamadas.Pop()
	enExpresion := ctx.GetParent().(antlr.RuleContext).GetRuleIndex() == parser.BabyDuckParserRULE_factor
	id := ctx.ID().GetSymbol()

	if ll.f == nil {
		if enExpresion {
			a.PilaO.Push(Operando{Dir: -1, Nombre: id.GetText()})
			a.PTipos.Push(tipoError)
		}
		return
	}
	f := ll.f
	if ll.k != len(f.Parametros) {
		a.error(id, "la función '%s' espera %d argumentos y recibió %d", f.Nombre, len(f.Parametros), ll.k)
	}
	a.Fila.Agregar(Cuadruplo{Op: "GOSUB", Izq: etiqueta(f.Nombre), Der: nada, Res: num(f.Inicio)})

	if !enExpresion {
		return
	}
	if f.Tipo == Void {
		a.error(id, "la función '%s' es void y no regresa valor", f.Nombre)
		a.PilaO.Push(Operando{Dir: -1, Nombre: f.Nombre})
		a.PTipos.Push(tipoError)
		return
	}
	temp := a.nuevoTemporal(f.Tipo, id)
	a.Fila.Agregar(Cuadruplo{Op: "=", Izq: Operando{Dir: f.DirRetorno, Nombre: f.Nombre}, Der: nada, Res: temp})
	a.PilaO.Push(temp)
	a.PTipos.Push(f.Tipo)
}
