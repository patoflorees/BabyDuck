package semantica

import (
	"babyduck/parser"

	"github.com/antlr4-go/antlr/v4"
)

// PN21: program id ;  - GOTO a main (pendiente).
func (a *Analizador) pn21GotoMain() {
	a.Fila.Agregar(Cuadruplo{Op: "GOTO", Izq: nada, Der: nada, Res: nada})
	a.PSaltos.Push(a.Fila.Len())
}

// PN22: main  - llena el GOTO del inicio y reinicia los temporales.
func (a *Analizador) pn22Main() {
	a.Fila.Llenar(a.PSaltos.Pop(), a.Fila.Siguiente())
	a.programa.Inicio = a.Fila.Siguiente()
	a.Mem.Reiniciar(TempInt, TempFloat)
	a.numTemp = 0
}

// PN23: end  - genera END y guarda los recursos globales.
func (a *Analizador) ExitPrograma(ctx *parser.ProgramaContext) {
	a.Fila.Agregar(Cuadruplo{Op: "END", Izq: nada, Der: nada, Res: nada})
	a.programa.Recursos = Recursos{
		Int: a.Mem.Usadas(GlobalInt), Float: a.Mem.Usadas(GlobalFloat),
		TempInt: a.Mem.Usadas(TempInt), TempFloat: a.Mem.Usadas(TempFloat),
	}
}

// PN24: ) de if o while  - el resultado debe ser int; genera GOTOF pendiente.
func (a *Analizador) pn24GotoF(pos antlr.Token) {
	cond, tipo := a.PilaO.Pop(), a.PTipos.Pop()
	if tipo != Int && tipo != tipoError {
		a.error(pos, "la condición debe ser de tipo int (es %s)", tipo)
	}
	a.Fila.Agregar(Cuadruplo{Op: "GOTOF", Izq: cond, Der: nada, Res: nada})
	a.PSaltos.Push(a.Fila.Len())
}

// PN25: else  - GOTO pendiente al final y llena el GOTOF con el inicio del else.
func (a *Analizador) pn25Else() {
	falso := a.PSaltos.Pop()
	a.Fila.Agregar(Cuadruplo{Op: "GOTO", Izq: nada, Der: nada, Res: nada})
	a.PSaltos.Push(a.Fila.Len())
	a.Fila.Llenar(falso, a.Fila.Siguiente())
}

// PN26: fin del if  - llena el salto pendiente con el siguiente cuádruplo.
func (a *Analizador) ExitCondition(ctx *parser.ConditionContext) {
	a.Fila.Llenar(a.PSaltos.Pop(), a.Fila.Siguiente())
}

// PN27 (en VisitTerminal): while  - guarda a dónde regresar.

// PN28: fin del while  - GOTO al inicio y llena el GOTOF con la salida.
func (a *Analizador) ExitCycle(ctx *parser.CycleContext) {
	falso := a.PSaltos.Pop()
	regreso := a.PSaltos.Pop()
	a.Fila.Agregar(Cuadruplo{Op: "GOTO", Izq: nada, Der: nada, Res: num(regreso)})
	a.Fila.Llenar(falso, a.Fila.Siguiente())
}
