package semantica

import (
	"fmt"

	"babyduck/parser"

	"github.com/antlr4-go/antlr/v4"
)

// tipoError marca un operando cuyo tipo no se conoce (por un error previo);
// sirve para no repetir errores en cascada.
const tipoError Tipo = "error"

// fondoFalso se mete a la pila de operadores al abrir paréntesis.
const fondoFalso = "("

// VisitTerminal se ejecuta con cada token. La regla que contiene al token
// se identifica con su número (GetRuleIndex).
func (a *Analizador) VisitTerminal(node antlr.TerminalNode) {
	tok := node.GetSymbol().GetTokenType()
	switch node.GetParent().(antlr.RuleContext).GetRuleIndex() {
	case parser.BabyDuckParserRULE_exp: // PN10: + o -
		a.POper.Push(node.GetText())
	case parser.BabyDuckParserRULE_termino: // PN11: * o /
		a.POper.Push(node.GetText())
	case parser.BabyDuckParserRULE_expresion: // PN14: > < !=
		a.POper.Push(node.GetText())
	case parser.BabyDuckParserRULE_factor, parser.BabyDuckParserRULE_llamada:
		if tok == parser.BabyDuckParserLPAREN { // PN16: fondo falso
			a.POper.Push(fondoFalso)
		} else if tok == parser.BabyDuckParserRPAREN { // PN17: quita el fondo falso
			a.POper.Pop()
		}
	case parser.BabyDuckParserRULE_programa:
		if tok == parser.BabyDuckParserSEMI { // PN21
			a.pn21GotoMain()
		} else if tok == parser.BabyDuckParserMAIN { // PN22
			a.pn22Main()
		}
	case parser.BabyDuckParserRULE_condition:
		if tok == parser.BabyDuckParserRPAREN { // PN24
			a.pn24GotoF(node.GetSymbol())
		} else if tok == parser.BabyDuckParserELSE { // PN25
			a.pn25Else()
		}
	case parser.BabyDuckParserRULE_cycle:
		if tok == parser.BabyDuckParserWHILE { // PN27
			a.PSaltos.Push(a.Fila.Siguiente())
		} else if tok == parser.BabyDuckParserRPAREN { // PN24
			a.pn24GotoF(node.GetSymbol())
		}
	}
}

// PN9: id o constante - pilas de operandos y tipos.
// PN12: si arriba de POper hay * o /, se genera el cuádruplo.
func (a *Analizador) ExitFactor(ctx *parser.FactorContext) {
	if ctx.ID() != nil || ctx.Cte() != nil {
		op, tipo := a.operandoDeFactor(ctx)
		if ctx.MINUS() != nil && ctx.ID() != nil {
			// -x se traduce como 0 - x
			a.PilaO.Push(a.constante("0", Int))
			a.PTipos.Push(Int)
			a.PilaO.Push(op)
			a.PTipos.Push(tipo)
			a.generarOperacion("-", ctx.GetStart())
		} else {
			a.PilaO.Push(op)
			a.PTipos.Push(tipo)
		}
	}

	if op, ok := a.POper.Top(); ok && (op == "*" || op == "/") {
		a.generarOperacion(a.POper.Pop(), ctx.GetStart())
	}
}

// PN13: al terminar un término, si arriba de POper hay + o -, se genera.
func (a *Analizador) ExitTermino(ctx *parser.TerminoContext) {
	if op, ok := a.POper.Top(); ok && (op == "+" || op == "-") {
		a.generarOperacion(a.POper.Pop(), ctx.GetStart())
	}
}

// PN15: al terminar la segunda exp, si arriba hay un relacional, se genera.
func (a *Analizador) ExitExp(ctx *parser.ExpContext) {
	if op, ok := a.POper.Top(); ok && (op == ">" || op == "<" || op == "!=") {
		a.generarOperacion(a.POper.Pop(), ctx.GetStart())
	}
}

// PN18: id = EXPRESIÓN ;  - revisa tipos con el cubo y genera (=, valor, _, id).
func (a *Analizador) ExitAssign(ctx *parser.AssignContext) {
	valor, tValor := a.PilaO.Pop(), a.PTipos.Pop()
	id := ctx.ID().GetSymbol()
	destino := Operando{Dir: -1, Nombre: id.GetText()}
	if v, ok := a.buscarVariable(id.GetText()); ok {
		destino.Dir = v.Dir
		if tValor != tipoError {
			if _, valido := ResultadoCubo(v.Tipo, "=", tValor); !valido {
				a.error(id, "no se puede asignar un valor %s a '%s' (%s)", tValor, v.Nombre, v.Tipo)
			}
		}
	}
	a.Fila.Agregar(Cuadruplo{Op: "=", Izq: valor, Der: nada, Res: destino})
}

// PN19: cada elemento de print genera (PRINT, _, _, valor).
func (a *Analizador) ExitPrint_item(ctx *parser.Print_itemContext) {
	var valor Operando
	if ctx.CTE_STRING() != nil {
		valor = a.constante(ctx.CTE_STRING().GetText(), Cadena)
	} else {
		valor = a.PilaO.Pop()
		a.PTipos.Pop()
	}
	a.Fila.Agregar(Cuadruplo{Op: "PRINT", Izq: nada, Der: nada, Res: valor})
}

// PN31: fin de print - (PRINTLN, _, _, _): salto de línea.
func (a *Analizador) ExitPrint(ctx *parser.PrintContext) {
	a.Fila.Agregar(Cuadruplo{Op: "PRINTLN", Izq: nada, Der: nada, Res: nada})
}

// PN20: read(id) genera (READ, _, _, id).
func (a *Analizador) ExitRead(ctx *parser.ReadContext) {
	id := ctx.ID().GetText()
	destino := Operando{Dir: -1, Nombre: id}
	if v, ok := a.buscarVariable(id); ok {
		destino.Dir = v.Dir
	}
	a.Fila.Agregar(Cuadruplo{Op: "READ", Izq: nada, Der: nada, Res: destino})
}

// generarOperacion saca dos operandos y sus tipos, valida con el cubo,
// genera el cuádruplo con un temporal nuevo y mete el temporal a las pilas.
func (a *Analizador) generarOperacion(op string, pos antlr.Token) {
	der, tDer := a.PilaO.Pop(), a.PTipos.Pop()
	izq, tIzq := a.PilaO.Pop(), a.PTipos.Pop()

	tRes := tipoError
	if tIzq != tipoError && tDer != tipoError {
		if t, ok := ResultadoCubo(tIzq, op, tDer); ok {
			tRes = t
		} else {
			a.error(pos, "tipos incompatibles: %s %s %s", tIzq, op, tDer)
		}
	}

	temp := a.nuevoTemporal(tRes, pos)
	a.Fila.Agregar(Cuadruplo{Op: op, Izq: izq, Der: der, Res: temp})
	a.PilaO.Push(temp)
	a.PTipos.Push(tRes)
}

// nuevoTemporal reserva una dirección temporal del tipo indicado.
func (a *Analizador) nuevoTemporal(t Tipo, pos antlr.Token) Operando {
	a.numTemp++
	return Operando{Dir: a.asignar(baseTemporal(t), pos), Nombre: fmt.Sprintf("t%d", a.numTemp)}
}

// constante regresa el operando de una constante; la primera vez que
// aparece le asigna dirección en la tabla de constantes.
func (a *Analizador) constante(valor string, tipo Tipo) Operando {
	c, ok := a.Ctes.Buscar(valor, tipo)
	if !ok {
		base := CteInt
		if tipo == Float {
			base = CteFloat
		} else if tipo == Cadena {
			base = CteString
		}
		dir, _ := a.Mem.Asignar(base)
		c = &Constante{Valor: valor, Tipo: tipo, Dir: dir}
		a.Ctes.Agregar(c)
	}
	return Operando{Dir: c.Dir, Nombre: valor}
}

// operandoDeFactor regresa el operando y el tipo de un id o constante.
func (a *Analizador) operandoDeFactor(ctx *parser.FactorContext) (Operando, Tipo) {
	if ctx.ID() != nil {
		if v, ok := a.buscarVariable(ctx.ID().GetText()); ok {
			return Operando{Dir: v.Dir, Nombre: v.Nombre}, v.Tipo
		}
		return Operando{Dir: -1, Nombre: ctx.ID().GetText()}, tipoError // el error ya lo reportó PN7
	}
	texto := ctx.Cte().GetText()
	if ctx.MINUS() != nil {
		texto = "-" + texto // constante negativa
	}
	if ctx.Cte().CTE_FLOAT() != nil {
		return a.constante(texto, Float), Float
	}
	return a.constante(texto, Int), Int
}
