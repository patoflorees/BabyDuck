package vm

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"babyduck/semantica"
)

// MaxProfundidad limita las llamadas anidadas (recursión infinita).
const MaxProfundidad = 10000

// Valor es lo que se lee o escribe en una casilla.
type Valor struct {
	EsFloat bool
	Int     int
	Float   float64
	Texto   string // solo constantes string
}

func (v Valor) comoFloat() float64 {
	if v.EsFloat {
		return v.Float
	}
	return float64(v.Int)
}

// MaquinaVirtual guarda la memoria de ejecución y el estado del programa.
type MaquinaVirtual struct {
	cuads  []semantica.Cuadruplo
	dir    *semantica.DirectorioFunciones
	global Memoria
	ctes   Constantes

	pila       []*Marco // pila de ejecución: el último es el marco actual
	pendientes []*Marco // marcos creados por ERA que aún no hacen GOSUB

	ip      int  // número del cuádruplo actual (desde 1)
	enLinea bool // ya se imprimió algo en el renglón actual
	in      *bufio.Reader
	out     io.Writer
}

// ErrorEjecucion es un error en tiempo de ejecución.
type ErrorEjecucion struct {
	Cuadruplo int
	Mensaje   string
}

func (e *ErrorEjecucion) Error() string {
	return fmt.Sprintf("Error de ejecución en el cuádruplo %d: %s", e.Cuadruplo, e.Mensaje)
}

// Nueva prepara la memoria de ejecución: memoria global, constantes y el
// marco de main (solo usa temporales).
func Nueva(cuads []semantica.Cuadruplo, dir *semantica.DirectorioFunciones,
	ctes *semantica.TablaConstantes, in io.Reader, out io.Writer) *MaquinaVirtual {

	programa := dir.Lista()[0]
	m := &MaquinaVirtual{
		cuads:  cuads,
		dir:    dir,
		global: NuevaMemoria(programa.Recursos.Int, programa.Recursos.Float),
		in:     bufio.NewReader(in),
		out:    out,
	}

	// Constantes: cada una va en el índice que indica su dirección.
	var nInt, nFloat, nStr int
	for _, c := range ctes.Lista() {
		seg, i := Traducir(c.Dir)
		switch seg {
		case segCteInt:
			nInt = max(nInt, i+1)
		case segCteFloat:
			nFloat = max(nFloat, i+1)
		case segCteString:
			nStr = max(nStr, i+1)
		}
	}
	m.ctes = Constantes{Int: make([]int, nInt), Float: make([]float64, nFloat), String: make([]string, nStr)}
	for _, c := range ctes.Lista() {
		seg, i := Traducir(c.Dir)
		switch seg {
		case segCteInt:
			m.ctes.Int[i], _ = strconv.Atoi(c.Valor)
		case segCteFloat:
			m.ctes.Float[i], _ = strconv.ParseFloat(c.Valor, 64)
		case segCteString:
			m.ctes.String[i] = strings.Trim(c.Valor, `"`)
		}
	}

	m.pila = []*Marco{NuevoMarco(programa)} // marco de main
	m.pila[0].Locales = NuevaMemoria(0, 0)
	return m
}

func (m *MaquinaVirtual) actual() *Marco { return m.pila[len(m.pila)-1] }

// leer regresa el valor guardado en una dirección virtual del marco actual.
func (m *MaquinaVirtual) leer(dir int) Valor {
	seg, i := Traducir(dir)
	mc := m.actual()
	switch seg {
	case segGlobalInt:
		return Valor{Int: m.global.Int[i]}
	case segGlobalFloat:
		return Valor{EsFloat: true, Float: m.global.Float[i]}
	case segLocalInt:
		return Valor{Int: mc.Locales.Int[i]}
	case segLocalFloat:
		return Valor{EsFloat: true, Float: mc.Locales.Float[i]}
	case segTempInt:
		return Valor{Int: mc.Temporales.Int[i]}
	case segTempFloat:
		return Valor{EsFloat: true, Float: mc.Temporales.Float[i]}
	case segCteInt:
		return Valor{Int: m.ctes.Int[i]}
	case segCteFloat:
		return Valor{EsFloat: true, Float: m.ctes.Float[i]}
	case segCteString:
		return Valor{Texto: m.ctes.String[i]}
	}
	panic(fmt.Sprintf("dirección inválida %d", dir))
}

// escribir guarda un valor en una dirección del marco indicado. Si la
// casilla es int y el valor es float, se trunca (el cubo ya lo evitó);
// si la casilla es float y el valor es int, se convierte.
func (m *MaquinaVirtual) escribir(mc *Marco, dir int, v Valor) {
	seg, i := Traducir(dir)
	switch seg {
	case segGlobalInt:
		m.global.Int[i] = int(v.comoFloat())
	case segGlobalFloat:
		m.global.Float[i] = v.comoFloat()
	case segLocalInt:
		mc.Locales.Int[i] = int(v.comoFloat())
	case segLocalFloat:
		mc.Locales.Float[i] = v.comoFloat()
	case segTempInt:
		mc.Temporales.Int[i] = int(v.comoFloat())
	case segTempFloat:
		mc.Temporales.Float[i] = v.comoFloat()
	default:
		panic(fmt.Sprintf("no se puede escribir en la dirección %d", dir))
	}
}

// Ejecutar corre el programa desde el cuádruplo 1 hasta END.
// fallo cierra el renglón que quedó a medias y arma el error con el cuádruplo actual.
func (m *MaquinaVirtual) fallo(msg string) error {
	if m.enLinea {
		fmt.Fprintln(m.out)
		m.enLinea = false
	}
	return &ErrorEjecucion{m.ip, msg}
}

func (m *MaquinaVirtual) Ejecutar() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = m.fallo(fmt.Sprint(r))
		}
	}()
	m.ip = 1
	for {
		q := m.cuads[m.ip-1]
		siguiente := m.ip + 1

		switch q.Op {
		case "+", "-", "*", "/":
			res, e := aritmetica(q.Op, m.leer(q.Izq.Dir), m.leer(q.Der.Dir))
			if e != "" {
				return m.fallo(e)
			}
			m.escribir(m.actual(), q.Res.Dir, res)

		case ">", "<", "!=":
			m.escribir(m.actual(), q.Res.Dir, relacional(q.Op, m.leer(q.Izq.Dir), m.leer(q.Der.Dir)))

		case "=":
			m.escribir(m.actual(), q.Res.Dir, m.leer(q.Izq.Dir))

		case "GOTO":
			siguiente = q.Res.Dir

		case "GOTOF":
			if m.leer(q.Izq.Dir).comoFloat() == 0 {
				siguiente = q.Res.Dir
			}

		case "PRINT":
			if m.enLinea {
				fmt.Fprint(m.out, " ")
			}
			fmt.Fprint(m.out, formatear(m.leer(q.Res.Dir), q.Res.Dir))
			m.enLinea = true

		case "PRINTLN":
			fmt.Fprintln(m.out)
			m.enLinea = false

		case "READ":
			if e := m.leerEntrada(q.Res.Dir); e != "" {
				return m.fallo(e)
			}

		case "ERA":
			f, _ := m.dir.Buscar(q.Res.Nombre)
			m.pendientes = append(m.pendientes, NuevoMarco(f))

		case "PARAM":
			nuevo := m.pendientes[len(m.pendientes)-1]
			p := nuevo.Funcion.Parametros[q.Res.Dir-1]
			m.escribir(nuevo, p.Dir, m.leer(q.Izq.Dir)) // se lee en el marco actual, se escribe en el nuevo

		case "GOSUB":
			if len(m.pila) >= MaxProfundidad {
				return m.fallo("desbordamiento de pila (demasiadas llamadas anidadas)")
			}
			nuevo := m.pendientes[len(m.pendientes)-1]
			m.pendientes = m.pendientes[:len(m.pendientes)-1]
			nuevo.Retorno = m.ip + 1
			m.pila = append(m.pila, nuevo)
			siguiente = q.Res.Dir

		case "ENDFUNC":
			terminado := m.pila[len(m.pila)-1]
			m.pila = m.pila[:len(m.pila)-1]
			siguiente = terminado.Retorno

		case "END":
			return nil

		default:
			return m.fallo("código de operación desconocido " + q.Op)
		}
		m.ip = siguiente
	}
}

func aritmetica(op string, a, b Valor) (Valor, string) {
	if !a.EsFloat && !b.EsFloat {
		switch op {
		case "+":
			return Valor{Int: a.Int + b.Int}, ""
		case "-":
			return Valor{Int: a.Int - b.Int}, ""
		case "*":
			return Valor{Int: a.Int * b.Int}, ""
		case "/":
			if b.Int == 0 {
				return Valor{}, "división entre cero"
			}
			return Valor{Int: a.Int / b.Int}, ""
		}
	}
	x, y := a.comoFloat(), b.comoFloat()
	switch op {
	case "+":
		return Valor{EsFloat: true, Float: x + y}, ""
	case "-":
		return Valor{EsFloat: true, Float: x - y}, ""
	case "*":
		return Valor{EsFloat: true, Float: x * y}, ""
	}
	if y == 0 {
		return Valor{}, "división entre cero"
	}
	return Valor{EsFloat: true, Float: x / y}, ""
}

// relacional regresa 1 (true) o 0 (false), como dice el cubo.
func relacional(op string, a, b Valor) Valor {
	x, y := a.comoFloat(), b.comoFloat()
	r := false
	switch op {
	case ">":
		r = x > y
	case "<":
		r = x < y
	case "!=":
		r = x != y
	}
	if r {
		return Valor{Int: 1}
	}
	return Valor{Int: 0}
}

// leerEntrada lee una palabra de la entrada y la guarda según el tipo de la variable.
func (m *MaquinaVirtual) leerEntrada(dir int) string {
	var palabra string
	if _, err := fmt.Fscan(m.in, &palabra); err != nil {
		return "no hay más datos de entrada para read"
	}
	seg, _ := Traducir(dir)
	if seg == segGlobalFloat || seg == segLocalFloat {
		f, err := strconv.ParseFloat(palabra, 64)
		if err != nil {
			return fmt.Sprintf("se esperaba un float y se leyó %q", palabra)
		}
		m.escribir(m.actual(), dir, Valor{EsFloat: true, Float: f})
		return ""
	}
	n, err := strconv.Atoi(palabra)
	if err != nil {
		return fmt.Sprintf("se esperaba un int y se leyó %q", palabra)
	}
	m.escribir(m.actual(), dir, Valor{Int: n})
	return ""
}

// formatear convierte un valor a texto para print. Un float siempre lleva punto.
func formatear(v Valor, dir int) string {
	seg, _ := Traducir(dir)
	if seg == segCteString {
		return v.Texto
	}
	if v.EsFloat {
		s := strconv.FormatFloat(v.Float, 'f', -1, 64)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		return s
	}
	return strconv.Itoa(v.Int)
}
