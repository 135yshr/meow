package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func TestPounceMarksAFunction(t *testing.T) {
	prog := parse(t, "pounce meow show(x int) {\n  nya(x)\n}\nmeow plain(x int) int { bring x }")
	if fn := prog.Stmts[0].(*ast.FuncStmt); !fn.Effect || fn.Name != "show" {
		t.Errorf("show: Effect = %v, want true", fn.Effect)
	}
	if fn := prog.Stmts[1].(*ast.FuncStmt); fn.Effect {
		t.Error("plain is marked")
	}
}

func TestPounceMarksAMethodAndAPoseMethod(t *testing.T) {
	prog := parse(t, `pose Logger {
  pounce meow log(msg string)
  meow name() string
}
groom Cat {
  pounce meow show() { nya(self.n) }
  meow get() int { bring self.n }
}`)
	pose := prog.Stmts[0].(*ast.TrickStmt)
	if !pose.Methods[0].Effect || pose.Methods[1].Effect {
		t.Errorf("pose methods: %+v", pose.Methods)
	}
	learn := prog.Stmts[1].(*ast.LearnStmt)
	if !learn.Methods[0].Effect || learn.Methods[1].Effect {
		t.Errorf("methods: show %v, get %v", learn.Methods[0].Effect, learn.Methods[1].Effect)
	}
}

func TestPounceMarksALambdaAndAFunctionType(t *testing.T) {
	prog := parse(t, `nyan f pounce paw(int) int = pounce paw(x int) { x }
nyan g paw(int) int = paw(x int) { x }
pounce paw(x int) { nya(x) }(1)`)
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
}

func TestPounceInParameterAndResultTypes(t *testing.T) {
	prog := parse(t, "meow run(f pounce paw(int), n int) pounce paw() {\n  bring f\n}")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if ft, ok := fn.Params[0].TypeAnn.(*ast.FuncTypeExpr); !ok || !ft.Effect {
		t.Errorf("f: %#v", fn.Params[0].TypeAnn)
	}
	if ft, ok := fn.ReturnType.(*ast.FuncTypeExpr); !ok || !ft.Effect {
		t.Errorf("result: %#v", fn.ReturnType)
	}
}

func TestPounceNeedsMeowOrPaw(t *testing.T) {
	for _, src := range []string{"pounce nya(1)", "nyan f = pounce 1", "meow f(x pounce int) {}"} {
		if _, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse(); len(errs) == 0 {
			t.Errorf("%q parsed", src)
		}
	}
}

// pounce is reserved, but http.pounce is a member name like any other.
func TestPounceIsStillAMemberName(t *testing.T) {
	parse(t, `nab "http"
nyan r = http.pounce("x")`)
}

// trill is gone: functions are pure by default. It stays reserved so that the
// old spelling is told what to write instead.
func TestTrillIsRefusedWithAMessage(t *testing.T) {
	_, errs := parser.New(lexer.New("trill meow f(x int) int {\n  bring x\n}\nnya(f(1))\n", "t.nyan").Tokens()).Parse()
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "functions are pure by default; remove trill (mark side effects with pounce instead)") {
		t.Fatalf("errors = %v", errs)
	}
}
