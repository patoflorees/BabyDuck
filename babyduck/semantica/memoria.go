package semantica

import (
	"fmt"
	"strings"
)

// Distribución de direcciones virtuales: cada segmento tiene 1000 casillas.
const (
	GlobalInt   = 1000
	GlobalFloat = 2000
	LocalInt    = 3000
	LocalFloat  = 4000
	TempInt     = 5000
	TempFloat   = 6000
	CteInt      = 7000
	CteFloat    = 8000
	CteString   = 9000

	TamSegmento = 1000
)

// Cadena es el tipo de las constantes string (solo se usan en print).
const Cadena Tipo = "string"

// Memoria lleva, por segmento, la siguiente dirección libre.
type Memoria struct {
	siguiente map[int]int // base del segmento - siguiente dirección
}

func NuevaMemoria() *Memoria {
	return &Memoria{siguiente: map[int]int{}}
}

// Asignar regresa la siguiente dirección del segmento (false si ya está lleno).
func (m *Memoria) Asignar(base int) (int, bool) {
	dir, ok := m.siguiente[base]
	if !ok {
		dir = base
	}
	if dir >= base+TamSegmento {
		return 0, false
	}
	m.siguiente[base] = dir + 1
	return dir, true
}

// Usadas regresa cuántas direcciones se han asignado en el segmento.
func (m *Memoria) Usadas(base int) int {
	if dir, ok := m.siguiente[base]; ok {
		return dir - base
	}
	return 0
}

// Reiniciar vuelve a empezar los segmentos indicados (al iniciar una función).
func (m *Memoria) Reiniciar(bases ...int) {
	for _, b := range bases {
		delete(m.siguiente, b)
	}
}

// baseVariable da el segmento de una variable según su ámbito y tipo.
func baseVariable(global bool, t Tipo) int {
	switch {
	case global && t == Float:
		return GlobalFloat
	case global:
		return GlobalInt
	case t == Float:
		return LocalFloat
	default:
		return LocalInt
	}
}

// baseTemporal da el segmento de un temporal según su tipo.
func baseTemporal(t Tipo) int {
	if t == Float {
		return TempFloat
	}
	return TempInt
}

// Constante es un renglón de la tabla de constantes.
type Constante struct {
	Valor string
	Tipo  Tipo
	Dir   int
}

// TablaConstantes: cada constante distinta recibe una sola dirección.
type TablaConstantes struct {
	ctes  map[string]*Constante
	orden []*Constante
}

func NuevaTablaConstantes() *TablaConstantes {
	return &TablaConstantes{ctes: map[string]*Constante{}}
}

// Buscar regresa la constante si ya tiene dirección.
func (t *TablaConstantes) Buscar(valor string, tipo Tipo) (*Constante, bool) {
	c, ok := t.ctes[string(tipo)+":"+valor]
	return c, ok
}

// Agregar guarda la constante con su dirección.
func (t *TablaConstantes) Agregar(c *Constante) {
	t.ctes[string(c.Tipo)+":"+c.Valor] = c
	t.orden = append(t.orden, c)
}

func (t *TablaConstantes) Lista() []*Constante { return t.orden }

// String imprime la tabla de constantes (opción -tablas).
func (t *TablaConstantes) String() string {
	var b strings.Builder
	for _, c := range t.orden {
		fmt.Fprintf(&b, "    %-6d %-7s %s\n", c.Dir, c.Tipo, c.Valor)
	}
	return b.String()
}
