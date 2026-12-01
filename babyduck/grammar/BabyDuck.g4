// BabyDuck.g4 tokens y gramática BabyDuck
// Patricio Flores García A00837334
// Reglas minúscula = parser; MAYÚSCULA = scanner.
grammar BabyDuck;

// ---------- Parser ----------

// <Programa>  program id ; [VARS] {FUNCS} main Body end
programa
    : PROGRAM ID SEMI vars? funcs* MAIN body END EOF
    ;

// <VARS>  var ( id {, id} : TYPE ; )+
vars
    : VAR var_decl+
    ;

var_decl
    : ID (COMMA ID)* COLON tipo SEMI
    ;

// <TYPE>  int | float
tipo
    : INT
    | FLOAT
    ;

// <FUNCS>  (void | TYPE) id ( [id : TYPE {, id : TYPE}] ) [ [VARS] Body ] ;
funcs
    : (VOID | tipo) ID LPAREN params? RPAREN LBRACKET vars? body RBRACKET SEMI
    ;

params
    : param (COMMA param)*
    ;

param
    : ID COLON tipo
    ;

// <Body>  { {STATEMENT} }
body
    : LBRACE statement* RBRACE
    ;

// <STATEMENT>  ASSIGN | CONDITION | CYCLE | F_Call | Print | Read | [ {STATEMENT} ]
statement
    : assign
    | condition
    | cycle
    | f_call
    | print
    | read
    | LBRACKET statement* RBRACKET
    ;

// <ASSIGN>  id = EXPRESION ;
assign
    : ID ASSIGN expresion SEMI
    ;

// <CONDITION>  if ( EXPRESION ) STATEMENT [else STATEMENT] ;
condition
    : IF LPAREN expresion RPAREN statement (ELSE statement)? SEMI
    ;

// <CYCLE>  while ( EXPRESION ) do STATEMENT ;
cycle
    : WHILE LPAREN expresion RPAREN DO statement SEMI
    ;

// <F_Call> como estatuto:  id ( [EXPRESION {, EXPRESION}] ) ;
f_call
    : llamada SEMI
    ;

// Llamada sin ';', para usarla también dentro de FACTOR.
llamada
    : ID LPAREN (expresion (COMMA expresion)*)? RPAREN
    ;

// <Print>  print ( (EXPRESION | cte.string) {, ...} ) ;
print
    : PRINT LPAREN print_item (COMMA print_item)* RPAREN SEMI
    ;

print_item
    : expresion
    | CTE_STRING
    ;

// <Read>  read ( id ) ;
read
    : READ LPAREN ID RPAREN SEMI
    ;

// <EXPRESION>  EXP [ (> | < | !=) EXP ]
expresion
    : exp ((GT | LT | NE) exp)?
    ;

// <EXP>  TÉRMINO { (+ | -) TÉRMINO }
exp
    : termino ((PLUS | MINUS) termino)*
    ;

// <TÉRMINO>  FACTOR { (* | /) FACTOR }
termino
    : factor ((MULT | DIV) factor)*
    ;

// <FACTOR>  ( EXPRESION ) | [+ | -] (id | CTE) | F_Call
factor
    : LPAREN expresion RPAREN
    | llamada
    | (PLUS | MINUS)? (ID | cte)
    ;

// <CTE>  cte_int | cte_float
cte
    : CTE_INT
    | CTE_FLOAT
    ;

// ---------- Scanner ----------
// Las palabras reservadas van antes que ID: si empatan gana la primera regla.

// Palabras reservadas
PROGRAM : 'program' ;
MAIN    : 'main' ;
END     : 'end' ;
VAR     : 'var' ;
INT     : 'int' ;
FLOAT   : 'float' ;
VOID    : 'void' ;
PRINT   : 'print' ;
READ    : 'read' ;
IF      : 'if' ;
ELSE    : 'else' ;
WHILE   : 'while' ;
DO      : 'do' ;

// Relacionales
NE      : '!=' ;
GT      : '>' ;
LT      : '<' ;

// Asignación y aritméticos
ASSIGN  : '=' ;
PLUS    : '+' ;
MINUS   : '-' ;
MULT    : '*' ;
DIV     : '/' ;

// Delimitadores
SEMI     : ';' ;
COMMA    : ',' ;
COLON    : ':' ;
LPAREN   : '(' ;
RPAREN   : ')' ;
LBRACE   : '{' ;
RBRACE   : '}' ;
LBRACKET : '[' ;
RBRACKET : ']' ;

// Constantes
CTE_FLOAT  : [0-9]+ '.' [0-9]+ ;
CTE_INT    : [0-9]+ ;
CTE_STRING : '"' ~["\r\n]* '"' ;

// Identificadores
ID : [a-zA-Z_] [a-zA-Z0-9_]* ;

// Espacios se ignoran
WS : [ \t\r\n]+ -> skip ;
