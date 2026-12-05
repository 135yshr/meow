package whisker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/whisker"
)

func parseWsk(t *testing.T, src string) *ast.Program {
	t.Helper()
	prog, errs := whisker.Parse(src, "p.wsk")
	if len(errs) > 0 {
		t.Fatalf("parse: %v\n%s", errs, src)
	}
	return prog
}

func TestEffectMarksAFunction(t *testing.T) {
	prog := parseWsk(t, "effect fn show(x Int) {\n  print(x)\n}\nfn plain(x Int) Int { return x }\n")
	if fn := prog.Stmts[0].(*ast.FuncStmt); !fn.Effect || fn.Name != "show" {
		t.Errorf("show: Effect = %v, want true", fn.Effect)
	}
	if fn := prog.Stmts[1].(*ast.FuncStmt); fn.Effect {
		t.Error("plain is marked")
	}
}

func TestEffectMarksAMethodAndAnInterfaceMethod(t *testing.T) {
	prog := parseWsk(t, `type Logger interface {
  effect log(msg String)
  name() String
  effect(x Int)
}
type Cat struct { n Int }
effect fn (c Cat) show() { print(c.n) }
fn (c Cat) get() Int { return c.n }
`)
	iface := prog.Stmts[0].(*ast.TrickStmt)
	if !iface.Methods[0].Effect || iface.Methods[1].Effect {
		t.Errorf("interface methods: %+v", iface.Methods)
	}
	// `effect(x int)` is a method named effect, not a marker.
	if iface.Methods[2].Name != "effect" || iface.Methods[2].Effect {
		t.Errorf("a method called effect: %+v", iface.Methods[2])
	}
	learn := prog.Stmts[2].(*ast.LearnStmt)
	if len(learn.Methods) != 2 || !learn.Methods[0].Effect || learn.Methods[1].Effect {
		t.Errorf("methods: %+v", learn.Methods)
	}
}

func TestEffectMarksALambdaAndAFunctionType(t *testing.T) {
	prog := parseWsk(t, "f effect fn(Int) Int := effect fn(x Int) { x }\ng fn(Int) Int := fn(x Int) { x }\neffect fn(x Int) { print(x) }(1)\n")
	f := prog.Stmts[0].(*ast.VarStmt)
	if ft, ok := f.TypeAnn.(*ast.FuncTypeExpr); !ok || !ft.Effect || ft.Return == nil {
		t.Errorf("f's type = %#v, want an effect function type with a result", f.TypeAnn)
	}
	if lam, ok := f.Value.(*ast.LambdaExpr); !ok || !lam.Effect {
		t.Errorf("f's value = %#v, want an effect lambda", f.Value)
	}
	g := prog.Stmts[1].(*ast.VarStmt)
	if ft := g.TypeAnn.(*ast.FuncTypeExpr); ft.Effect {
		t.Error("g's type is marked")
	}
	if lam := g.Value.(*ast.LambdaExpr); lam.Effect {
		t.Error("g's lambda is marked")
	}
	stmt := prog.Stmts[2].(*ast.ExprStmt)
	if lam, ok := stmt.Expr.(*ast.CallExpr).Fn.(*ast.LambdaExpr); !ok || !lam.Effect {
		t.Errorf("a statement that starts with effect fn is a lambda: %#v", stmt.Expr)
	}
}

func TestEffectInParameterAndResultTypes(t *testing.T) {
	prog := parseWsk(t, "fn run(f effect fn(Int), n Int) effect fn() {\n  return f\n}\n")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if ft, ok := fn.Params[0].TypeAnn.(*ast.FuncTypeExpr); !ok || !ft.Effect {
		t.Errorf("f: %#v", fn.Params[0].TypeAnn)
	}
	if ft, ok := fn.ReturnType.(*ast.FuncTypeExpr); !ok || !ft.Effect {
		t.Errorf("result: %#v", fn.ReturnType)
	}
}

// effect is a contextual word: a name anywhere but directly before fn.
func TestEffectIsAnOrdinaryName(t *testing.T) {
	prog := parseWsk(t, "effect := 1\nprint(effect + 1)\nfn f(effect Int) Int { return effect }\n")
	if v := prog.Stmts[0].(*ast.VarStmt); v.Name != "effect" {
		t.Errorf("binding = %q", v.Name)
	}
}

// `pure fn` is gone: functions are pure by default, so the word is refused with
// the way forward, and it is one message and no more.
func TestPureFnIsRefusedWithAMessage(t *testing.T) {
	_, errs := whisker.Parse("pure fn f(x Int) Int { return x }\nf(1)\n", "p.wsk")
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "functions are pure by default; remove pure (mark side effects with effect instead)") {
		t.Fatalf("errors = %v", errs)
	}
	// pure is still an ordinary name where fn does not follow.
	parseWsk(t, "pure := 1\nprint(pure)\n")
}
