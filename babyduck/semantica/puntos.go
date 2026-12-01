package semantica

import (
	"fmt"
	"strings"

	"babyduck/parser"

	"github.com/antlr4-go/antlr/v4"
)

// Error es un error semántico.
type Error struct {
	Linea   int
	Columna int
	Mensaje string
}

// Analizador implementa los puntos neurálgicos (PN) como métodos del
// listener que genera ANTLR. Los métodos que no se usan vienen vacíos
// de BaseBabyDuckListener.
type Analizador struct {
	*parser.BaseBabyDuckListener

	Dir      *DirectorioFunciones
	Errores  []Error
	programa *Funcion // ámbito global
	actual   *Funcion // ámbito actual

	// Pilas y fila de cuádruplos
	POper   Pila[string]   // operadores
	PilaO   Pila[Operando] // operandos (dirección + nombre)
	PTipos  Pila[Tipo]     // tipos de los operandos
	Fila    *FilaCuadruplos
	numTemp int // contador de temporales t# (se reinicia en cada función)

	// Memoria virtual, saltos y llamadas
	Mem       *Memoria
	Ctes      *TablaConstantes
	PSaltos   Pila[int]      // cuádruplos con salto pendiente
	PLlamadas Pila[*llamada] // llamadas en proceso (pueden anidarse)
}

// Analizar recorre el árbol, llena el directorio, genera los cuádruplos y regresa el analizador.
func Analizar(arbol antlr.Tree) *Analizador {
	a := &Analizador{
		BaseBabyDuckListener: &parser.BaseBabyDuckListener{},
		Dir:                  NuevoDirectorio(),
		Fila:                 &FilaCuadruplos{},
		Mem:                  NuevaMemoria(),
		Ctes:                 NuevaTablaConstantes(),
	}
	antlr.ParseTreeWalkerDefault.Walk(a, arbol)
	return a
}

// PN1: program id ;  - crea el directorio y registra el programa (ámbito global).
func (a *Analizador) EnterPrograma(ctx *parser.ProgramaContext) {
	id := ctx.ID().GetSymbol()
	a.programa = NuevaFuncion(id.GetText(), Programa, id.GetLine())
	a.Dir.Agregar(a.programa)
	a.actual = a.programa
}

// PN2: id {, id} : TYPE ;  - agrega cada id a la tabla del ámbito actual.
// Es Exit porque el tipo aparece al final.
func (a *Analizador) ExitVar_decl(ctx *parser.Var_declContext) {
	tipo := Tipo(ctx.Tipo().GetText())
	for _, id := range ctx.AllID() {
		a.declararVariable(id.GetSymbol(), tipo, false)
	}
}

// PN3: (void | TYPE) id (  - registra la función y cambia al ámbito local.
// También guarda dónde empieza, reinicia las direcciones locales y temporales
// y, si la función regresa valor, le reserva una dirección global de retorno.
func (a *Analizador) EnterFuncs(ctx *parser.FuncsContext) {
	tipo := Void
	if ctx.Tipo() != nil {
		tipo = Tipo(ctx.Tipo().GetText())
	}
	id := ctx.ID().GetSymbol()
	f := NuevaFuncion(id.GetText(), tipo, id.GetLine())

	if !a.Dir.Agregar(f) {
		previa, _ := a.Dir.Buscar(f.Nombre)
		a.error(id, "la función '%s' ya fue declarada (línea %d)", f.Nombre, previa.Linea)
	}
	a.actual = f // si está repetida se analiza igual, pero no queda en el directorio

	f.Inicio = a.Fila.Siguiente()
	a.Mem.Reiniciar(LocalInt, LocalFloat, TempInt, TempFloat)
	a.numTemp = 0
	if tipo != Void {
		f.DirRetorno = a.asignar(baseVariable(true, tipo), id)
	}
}

// PN4: id : TYPE (parámetro)  - a la tabla local y a la lista de parámetros.
func (a *Analizador) ExitParam(ctx *parser.ParamContext) {
	tipo := Tipo(ctx.Tipo().GetText())
	if v := a.declararVariable(ctx.ID().GetSymbol(), tipo, true); v != nil {
		a.actual.Parametros = append(a.actual.Parametros, v)
	}
}

// PN5: fin de la función  - genera ENDFUNC, guarda sus recursos y regresa al ámbito global.
func (a *Analizador) ExitFuncs(ctx *parser.FuncsContext) {
	a.Fila.Agregar(Cuadruplo{Op: "ENDFUNC", Izq: nada, Der: nada, Res: nada})
	a.actual.Recursos = Recursos{
		Int: a.Mem.Usadas(LocalInt), Float: a.Mem.Usadas(LocalFloat),
		TempInt: a.Mem.Usadas(TempInt), TempFloat: a.Mem.Usadas(TempFloat),
	}
	a.actual = a.programa
}

// PN6: id = ... ;  y  read(id) ;  - la variable debe existir.
func (a *Analizador) EnterAssign(ctx *parser.AssignContext) {
	a.usarVariable(ctx.ID().GetSymbol())
}

func (a *Analizador) EnterRead(ctx *parser.ReadContext) {
	a.usarVariable(ctx.ID().GetSymbol())
}

// PN7: id dentro de una expresión  - la variable debe existir.
func (a *Analizador) EnterFactor(ctx *parser.FactorContext) {
	if ctx.ID() != nil {
		a.usarVariable(ctx.ID().GetSymbol())
	}
}

// declararVariable agrega la variable al ámbito actual.
// Valida: variable doblemente declarada.
func (a *Analizador) declararVariable(id antlr.Token, tipo Tipo, esParametro bool) *Variable {
	v := &Variable{Nombre: id.GetText(), Tipo: tipo, Linea: id.GetLine(), EsParametro: esParametro}
	if !a.actual.Variables.Agregar(v) {
		previa, _ := a.actual.Variables.Buscar(v.Nombre)
		a.error(id, "la variable '%s' ya fue declarada en %s (línea %d)", v.Nombre, a.nombreAmbito(), previa.Linea)
		return nil
	}
	v.Dir = a.asignar(baseVariable(a.actual == a.programa, tipo), id)
	return v
}

// buscarVariable busca en el ámbito actual y luego en el global.
// Dentro de una función con tipo, su propio nombre es la variable de retorno.
func (a *Analizador) buscarVariable(nombre string) (*Variable, bool) {
	if v, ok := a.actual.Variables.Buscar(nombre); ok {
		return v, true
	}
	if v, ok := a.programa.Variables.Buscar(nombre); ok {
		return v, true
	}
	if f := a.actual; f != a.programa && f.Nombre == nombre && f.DirRetorno >= 0 {
		return &Variable{Nombre: nombre, Tipo: f.Tipo, Dir: f.DirRetorno}, true
	}
	return nil, false
}

// asignar pide una dirección del segmento; si ya no hay, reporta el error.
func (a *Analizador) asignar(base int, pos antlr.Token) int {
	dir, ok := a.Mem.Asignar(base)
	if !ok {
		a.error(pos, "se acabaron las direcciones del segmento %d", base)
	}
	return dir
}

// usarVariable valida: variable no declarada.
func (a *Analizador) usarVariable(id antlr.Token) {
	if _, ok := a.buscarVariable(id.GetText()); !ok {
		a.error(id, "la variable '%s' no está declarada", id.GetText())
	}
}

func (a *Analizador) nombreAmbito() string {
	if a.actual == a.programa {
		return "el ámbito global"
	}
	return "la función '" + a.actual.Nombre + "'"
}

func (a *Analizador) error(t antlr.Token, formato string, args ...interface{}) {
	a.Errores = append(a.Errores, Error{
		Linea:   t.GetLine(),
		Columna: t.GetColumn() + 1,
		Mensaje: fmt.Sprintf(formato, args...),
	})
}

// String imprime el directorio y sus tablas (opción -tablas).
func (d *DirectorioFunciones) String() string {
	var b strings.Builder
	for _, f := range d.Lista() {
		var ps []string
		for _, p := range f.Parametros {
			ps = append(ps, p.Nombre+" : "+string(p.Tipo))
		}
		r := f.Recursos
		if f.Tipo == Programa {
			fmt.Fprintf(&b, "[programa] %s   (globales; main empieza en el cuádruplo %d)\n", f.Nombre, f.Inicio)
		} else {
			fmt.Fprintf(&b, "[%s] %s(%s)   inicio: %d", f.Tipo, f.Nombre, strings.Join(ps, ", "), f.Inicio)
			if f.DirRetorno >= 0 {
				fmt.Fprintf(&b, "   retorno: %d", f.DirRetorno)
			}
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "    recursos: %d int, %d float, %d temp int, %d temp float\n", r.Int, r.Float, r.TempInt, r.TempFloat)
		if len(f.Variables.Lista()) == 0 {
			b.WriteString("    (sin variables)\n")
		}
		for _, v := range f.Variables.Lista() {
			extra := ""
			if v.EsParametro {
				extra = "  parámetro"
			}
			fmt.Fprintf(&b, "    %-10s %-6s dir %-5d línea %d%s\n", v.Nombre, v.Tipo, v.Dir, v.Linea, extra)
		}
	}
	return b.String()
}
