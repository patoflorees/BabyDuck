package semantica

// Variable es un renglón de una tabla de variables.
type Variable struct {
	Nombre      string
	Tipo        Tipo
	Linea       int
	EsParametro bool
	Dir         int // dirección virtual
}

// TablaVariables guarda las variables de un ámbito.
// map para buscar/agregar en O(1); orden conserva el orden de declaración.
type TablaVariables struct {
	vars  map[string]*Variable
	orden []string
}

func NuevaTablaVariables() *TablaVariables {
	return &TablaVariables{vars: map[string]*Variable{}}
}

// Agregar regresa false si la variable ya existía, no la inserta.
func (t *TablaVariables) Agregar(v *Variable) bool {
	if _, existe := t.vars[v.Nombre]; existe {
		return false
	}
	t.vars[v.Nombre] = v
	t.orden = append(t.orden, v.Nombre)
	return true
}

func (t *TablaVariables) Buscar(nombre string) (*Variable, bool) {
	v, ok := t.vars[nombre]
	return v, ok
}

// Lista regresa las variables en orden de declaración.
func (t *TablaVariables) Lista() []*Variable {
	out := make([]*Variable, 0, len(t.orden))
	for _, n := range t.orden {
		out = append(out, t.vars[n])
	}
	return out
}

// Funcion es un renglón del directorio de funciones.
type Funcion struct {
	Nombre     string
	Tipo       Tipo        // void, int, float o programa
	Parametros []*Variable // en orden
	Variables  *TablaVariables
	Linea      int

	Inicio     int      // número del primer cuádruplo de la función
	DirRetorno int      // dirección global donde se guarda el valor de retorno (-1 si es void)
	Recursos   Recursos // cuántas direcciones usa (ERA)
}

// Recursos que ocupa una función: variables (parámetros y locales) y temporales.
type Recursos struct {
	Int, Float, TempInt, TempFloat int
}

func NuevaFuncion(nombre string, tipo Tipo, linea int) *Funcion {
	return &Funcion{Nombre: nombre, Tipo: tipo, Variables: NuevaTablaVariables(), Linea: linea, DirRetorno: -1}
}

// DirectorioFunciones guarda todas las funciones.
// La primera entrada es el programa; su tabla es la tabla global.
type DirectorioFunciones struct {
	funcs map[string]*Funcion
	orden []string
}

func NuevoDirectorio() *DirectorioFunciones {
	return &DirectorioFunciones{funcs: map[string]*Funcion{}}
}

// Agregar regresa false si la función ya existía, no la inserta.
func (d *DirectorioFunciones) Agregar(f *Funcion) bool {
	if _, existe := d.funcs[f.Nombre]; existe {
		return false
	}
	d.funcs[f.Nombre] = f
	d.orden = append(d.orden, f.Nombre)
	return true
}

func (d *DirectorioFunciones) Buscar(nombre string) (*Funcion, bool) {
	f, ok := d.funcs[nombre]
	return f, ok
}

// Lista regresa las funciones en orden de declaración.
func (d *DirectorioFunciones) Lista() []*Funcion {
	out := make([]*Funcion, 0, len(d.orden))
	for _, n := range d.orden {
		out = append(out, d.funcs[n])
	}
	return out
}
