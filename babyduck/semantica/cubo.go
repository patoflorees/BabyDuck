// package semantica contiene el CS, el DF, las TV, y los PN de BabyDuck.
package semantica

// Tipo es un tipo de dato de BabyDuck.
type Tipo string

const (
	Int      Tipo = "int"
	Float    Tipo = "float"
	Void     Tipo = "void"     // solo funciones
	Programa Tipo = "programa" // entrada del programa en el directorio (ámbito global)
)

type claveCubo struct {
	izq Tipo
	op  string
	der Tipo
}

// cubo: (izq, op, der) - tipo resultante.
// Una combinación que no está en el mapa es un error de tipos.
var cubo = map[claveCubo]Tipo{
	// Aritméticos
	{Int, "+", Int}: Int, {Int, "+", Float}: Float, {Float, "+", Int}: Float, {Float, "+", Float}: Float,
	{Int, "-", Int}: Int, {Int, "-", Float}: Float, {Float, "-", Int}: Float, {Float, "-", Float}: Float,
	{Int, "*", Int}: Int, {Int, "*", Float}: Float, {Float, "*", Int}: Float, {Float, "*", Float}: Float,
	{Int, "/", Int}: Int, {Int, "/", Float}: Float, {Float, "/", Int}: Float, {Float, "/", Float}: Float,

	// Relacionales: resultado int (1 verdadero, 0 falso)
	{Int, ">", Int}: Int, {Int, ">", Float}: Int, {Float, ">", Int}: Int, {Float, ">", Float}: Int,
	{Int, "<", Int}: Int, {Int, "<", Float}: Int, {Float, "<", Int}: Int, {Float, "<", Float}: Int,
	{Int, "!=", Int}: Int, {Int, "!=", Float}: Int, {Float, "!=", Int}: Int, {Float, "!=", Float}: Int,

	// Asignación (izq = variable). int = float no se permite.
	{Int, "=", Int}: Int, {Float, "=", Float}: Float, {Float, "=", Int}: Float,
}

// ResultadoCubo regresa el tipo de "izq op der" y si la operación es válida.
func ResultadoCubo(izq Tipo, op string, der Tipo) (Tipo, bool) {
	t, ok := cubo[claveCubo{izq, op, der}]
	return t, ok
}
