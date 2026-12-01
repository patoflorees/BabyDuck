package semantica

import (
	"fmt"
	"strings"
)

// Pila genérica (LIFO). Se usa para operadores, operandos, tipos, saltos y llamadas.
type Pila[T any] struct {
	datos []T
}

func (p *Pila[T]) Push(x T) {
	p.datos = append(p.datos, x)
}

// Pop saca y regresa el elemento de arriba.
func (p *Pila[T]) Pop() T {
	n := len(p.datos) - 1
	x := p.datos[n]
	p.datos = p.datos[:n]
	return x
}

// Top regresa el elemento de arriba sin sacarlo (false si está vacía).
func (p *Pila[T]) Top() (T, bool) {
	var cero T
	if len(p.datos) == 0 {
		return cero, false
	}
	return p.datos[len(p.datos)-1], true
}

func (p *Pila[T]) Vacia() bool { return len(p.datos) == 0 }
func (p *Pila[T]) Len() int    { return len(p.datos) }

// Operando: dirección virtual y nombre (el nombre solo sirve para leer).
type Operando struct {
	Dir    int
	Nombre string
}

// nada representa un campo vacío del cuádruplo.
var nada = Operando{Dir: -1}

// num convierte un número (de cuádruplo o de parámetro) en operando.
func num(n int) Operando { return Operando{Dir: n, Nombre: fmt.Sprint(n)} }

// etiqueta es un operando que no es dirección (nombre de función).
func etiqueta(s string) Operando { return Operando{Dir: -2, Nombre: s} }

func (o Operando) dir() string {
	switch o.Dir {
	case -1:
		return "_"
	case -2:
		return o.Nombre
	}
	return fmt.Sprint(o.Dir)
}

func (o Operando) nombre() string {
	if o.Dir == -1 {
		return "_"
	}
	return o.Nombre
}

// Cuadruplo: (operador, operando izquierdo, operando derecho, resultado).
type Cuadruplo struct {
	Op            string
	Izq, Der, Res Operando
}

// String muestra el cuádruplo con direcciones: (+, 1000, 5000, 5001).
func (c Cuadruplo) String() string {
	return fmt.Sprintf("(%s, %s, %s, %s)", c.Op, c.Izq.dir(), c.Der.dir(), c.Res.dir())
}

// Legible muestra el mismo cuádruplo con nombres: (+, a, t1, t2).
func (c Cuadruplo) Legible() string {
	return fmt.Sprintf("(%s, %s, %s, %s)", c.Op, c.Izq.nombre(), c.Der.nombre(), c.Res.nombre())
}

// FilaCuadruplos (FIFO): los cuádruplos se agregan al final y se recorren en orden enumerados desde 1.
type FilaCuadruplos struct {
	cuads []Cuadruplo
}

func (f *FilaCuadruplos) Agregar(c Cuadruplo) { f.cuads = append(f.cuads, c) }
func (f *FilaCuadruplos) Lista() []Cuadruplo  { return f.cuads }
func (f *FilaCuadruplos) Len() int            { return len(f.cuads) }

// Siguiente es el número que tendrá el próximo cuádruplo.
func (f *FilaCuadruplos) Siguiente() int { return len(f.cuads) + 1 }

// Llenar completa el resultado de un salto pendiente.
func (f *FilaCuadruplos) Llenar(numCuad, destino int) {
	f.cuads[numCuad-1].Res = num(destino)
}

// String imprime la fila numerada, con direcciones y con nombres (opción -cuads).
func (f *FilaCuadruplos) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%4s  %-8s %-9s %-7s %-9s | %s\n", "#", "Op", "Izq", "Der", "Res", "con nombres")
	for i, c := range f.cuads {
		fmt.Fprintf(&b, "%4d  %-8s %-9s %-7s %-9s | %s\n", i+1, c.Op, c.Izq.dir(), c.Der.dir(), c.Res.dir(), c.Legible())
	}
	return b.String()
}
