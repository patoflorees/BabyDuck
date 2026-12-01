// Code generated from grammar/BabyDuck.g4 by ANTLR 4.13.1. DO NOT EDIT.

package parser // BabyDuck
import "github.com/antlr4-go/antlr/v4"

// BaseBabyDuckListener is a complete listener for a parse tree produced by BabyDuckParser.
type BaseBabyDuckListener struct{}

var _ BabyDuckListener = &BaseBabyDuckListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseBabyDuckListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseBabyDuckListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseBabyDuckListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseBabyDuckListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterPrograma is called when production programa is entered.
func (s *BaseBabyDuckListener) EnterPrograma(ctx *ProgramaContext) {}

// ExitPrograma is called when production programa is exited.
func (s *BaseBabyDuckListener) ExitPrograma(ctx *ProgramaContext) {}

// EnterVars is called when production vars is entered.
func (s *BaseBabyDuckListener) EnterVars(ctx *VarsContext) {}

// ExitVars is called when production vars is exited.
func (s *BaseBabyDuckListener) ExitVars(ctx *VarsContext) {}

// EnterVar_decl is called when production var_decl is entered.
func (s *BaseBabyDuckListener) EnterVar_decl(ctx *Var_declContext) {}

// ExitVar_decl is called when production var_decl is exited.
func (s *BaseBabyDuckListener) ExitVar_decl(ctx *Var_declContext) {}

// EnterTipo is called when production tipo is entered.
func (s *BaseBabyDuckListener) EnterTipo(ctx *TipoContext) {}

// ExitTipo is called when production tipo is exited.
func (s *BaseBabyDuckListener) ExitTipo(ctx *TipoContext) {}

// EnterFuncs is called when production funcs is entered.
func (s *BaseBabyDuckListener) EnterFuncs(ctx *FuncsContext) {}

// ExitFuncs is called when production funcs is exited.
func (s *BaseBabyDuckListener) ExitFuncs(ctx *FuncsContext) {}

// EnterParams is called when production params is entered.
func (s *BaseBabyDuckListener) EnterParams(ctx *ParamsContext) {}

// ExitParams is called when production params is exited.
func (s *BaseBabyDuckListener) ExitParams(ctx *ParamsContext) {}

// EnterParam is called when production param is entered.
func (s *BaseBabyDuckListener) EnterParam(ctx *ParamContext) {}

// ExitParam is called when production param is exited.
func (s *BaseBabyDuckListener) ExitParam(ctx *ParamContext) {}

// EnterBody is called when production body is entered.
func (s *BaseBabyDuckListener) EnterBody(ctx *BodyContext) {}

// ExitBody is called when production body is exited.
func (s *BaseBabyDuckListener) ExitBody(ctx *BodyContext) {}

// EnterStatement is called when production statement is entered.
func (s *BaseBabyDuckListener) EnterStatement(ctx *StatementContext) {}

// ExitStatement is called when production statement is exited.
func (s *BaseBabyDuckListener) ExitStatement(ctx *StatementContext) {}

// EnterAssign is called when production assign is entered.
func (s *BaseBabyDuckListener) EnterAssign(ctx *AssignContext) {}

// ExitAssign is called when production assign is exited.
func (s *BaseBabyDuckListener) ExitAssign(ctx *AssignContext) {}

// EnterCondition is called when production condition is entered.
func (s *BaseBabyDuckListener) EnterCondition(ctx *ConditionContext) {}

// ExitCondition is called when production condition is exited.
func (s *BaseBabyDuckListener) ExitCondition(ctx *ConditionContext) {}

// EnterCycle is called when production cycle is entered.
func (s *BaseBabyDuckListener) EnterCycle(ctx *CycleContext) {}

// ExitCycle is called when production cycle is exited.
func (s *BaseBabyDuckListener) ExitCycle(ctx *CycleContext) {}

// EnterF_call is called when production f_call is entered.
func (s *BaseBabyDuckListener) EnterF_call(ctx *F_callContext) {}

// ExitF_call is called when production f_call is exited.
func (s *BaseBabyDuckListener) ExitF_call(ctx *F_callContext) {}

// EnterLlamada is called when production llamada is entered.
func (s *BaseBabyDuckListener) EnterLlamada(ctx *LlamadaContext) {}

// ExitLlamada is called when production llamada is exited.
func (s *BaseBabyDuckListener) ExitLlamada(ctx *LlamadaContext) {}

// EnterPrint is called when production print is entered.
func (s *BaseBabyDuckListener) EnterPrint(ctx *PrintContext) {}

// ExitPrint is called when production print is exited.
func (s *BaseBabyDuckListener) ExitPrint(ctx *PrintContext) {}

// EnterPrint_item is called when production print_item is entered.
func (s *BaseBabyDuckListener) EnterPrint_item(ctx *Print_itemContext) {}

// ExitPrint_item is called when production print_item is exited.
func (s *BaseBabyDuckListener) ExitPrint_item(ctx *Print_itemContext) {}

// EnterRead is called when production read is entered.
func (s *BaseBabyDuckListener) EnterRead(ctx *ReadContext) {}

// ExitRead is called when production read is exited.
func (s *BaseBabyDuckListener) ExitRead(ctx *ReadContext) {}

// EnterExpresion is called when production expresion is entered.
func (s *BaseBabyDuckListener) EnterExpresion(ctx *ExpresionContext) {}

// ExitExpresion is called when production expresion is exited.
func (s *BaseBabyDuckListener) ExitExpresion(ctx *ExpresionContext) {}

// EnterExp is called when production exp is entered.
func (s *BaseBabyDuckListener) EnterExp(ctx *ExpContext) {}

// ExitExp is called when production exp is exited.
func (s *BaseBabyDuckListener) ExitExp(ctx *ExpContext) {}

// EnterTermino is called when production termino is entered.
func (s *BaseBabyDuckListener) EnterTermino(ctx *TerminoContext) {}

// ExitTermino is called when production termino is exited.
func (s *BaseBabyDuckListener) ExitTermino(ctx *TerminoContext) {}

// EnterFactor is called when production factor is entered.
func (s *BaseBabyDuckListener) EnterFactor(ctx *FactorContext) {}

// ExitFactor is called when production factor is exited.
func (s *BaseBabyDuckListener) ExitFactor(ctx *FactorContext) {}

// EnterCte is called when production cte is entered.
func (s *BaseBabyDuckListener) EnterCte(ctx *CteContext) {}

// ExitCte is called when production cte is exited.
func (s *BaseBabyDuckListener) ExitCte(ctx *CteContext) {}
