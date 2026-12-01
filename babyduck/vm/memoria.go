// package vm es la Máquina Virtual de BabyDuck: ejecuta la fila de cuadruplos que genera el compilador.
package vm

import "babyduck/semantica"

// Segmentos: la dirección virtual dividida entre 1000.
const (
	segGlobalInt   = semantica.GlobalInt / semantica.TamSegmento   // 1
	segGlobalFloat = semantica.GlobalFloat / semantica.TamSegmento // 2
	segLocalInt    = semantica.LocalInt / semantica.TamSegmento    // 3
	segLocalFloat  = semantica.LocalFloat / semantica.TamSegmento  // 4
	segTempInt     = semantica.TempInt / semantica.TamSegmento     // 5
	segTempFloat   = semantica.TempFloat / semantica.TamSegmento   // 6
	segCteInt      = semantica.CteInt / semantica.TamSegmento      // 7
	segCteFloat    = semantica.CteFloat / semantica.TamSegmento    // 8
	segCteString   = semantica.CteString / semantica.TamSegmento   // 9
)

// Traducir separa una dirección virtual en segmento e índice.
// Ejemplo: 5003 - segmento 5 (temporal int), índice 3.
func Traducir(dir int) (segmento, indice int) {
	return dir / semantica.TamSegmento, dir % semantica.TamSegmento
}

// Memoria es un bloque de memoria con una parte int y otra float.
// Se usa para la memoria global, las locales y los temporales.
type Memoria struct {
	Int   []int
	Float []float64
}

// NuevaMemoria reserva exactamente las casillas que se necesitan.
func NuevaMemoria(nInt, nFloat int) Memoria {
	return Memoria{Int: make([]int, nInt), Float: make([]float64, nFloat)}
}

// Marco (registro de activación) de una llamada a función.
type Marco struct {
	Funcion    *semantica.Funcion
	Locales    Memoria // parámetros y variables locales
	Temporales Memoria
	Retorno    int // cuádruplo al que se regresa con ENDFUNC
}

// NuevoMarco reserva la memoria según los recursos de la función.
func NuevoMarco(f *semantica.Funcion) *Marco {
	r := f.Recursos
	return &Marco{
		Funcion:    f,
		Locales:    NuevaMemoria(r.Int, r.Float),
		Temporales: NuevaMemoria(r.TempInt, r.TempFloat),
	}
}

// Constantes: se cargan una sola vez al iniciar la ejecución.
type Constantes struct {
	Int    []int
	Float  []float64
	String []string
}
