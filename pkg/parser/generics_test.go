package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func parseSource(src string) (*ast.Program, []*parser.ParseError) {
	return parser.New(lexer.New(src, "test.nyan").Tokens()).Parse()
}

func TestGenericFunction(t *testing.T) {
	prog := parse(t, "meow pick[A, T ordered](a A, b T) T { b }")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if len(fn.TypeParams) != 2 || fn.TypeParams[0].Name != "A" || fn.TypeParams[0].Constraint != "" ||
		fn.TypeParams[1].Name != "T" || fn.TypeParams[1].Constraint != "ordered" {
		t.Fatalf("type params = %+v", fn.TypeParams)
	}
	if len(fn.Params) != 2 {
		t.Fatalf("params = %+v", fn.Params)
	}
}

func TestGenericTypeExpressions(t *testing.T) {
	prog := parse(t, "meow f(xs litter[hunt[int]], d basket[string], f paw(litter[int]) hunt[int]) litter[int] { xs }")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	xs := fn.Params[0].TypeAnn.(*ast.BasicType)
	if xs.Name != "litter" || len(xs.Args) != 1 {
		t.Fatalf("xs = %+v", xs)
	}
	opt := xs.Args[0].(*ast.NamedType)
	if opt.Name != "__Option" || len(opt.Args) != 1 || opt.Args[0].(*ast.BasicType).Name != "int" {
		t.Errorf("Option[int] = %+v", opt)
	}
	if d := fn.Params[1].TypeAnn.(*ast.BasicType); d.Name != "basket" || len(d.Args) != 1 {
		t.Errorf("d = %+v", d)
	}
	ft := fn.Params[2].TypeAnn.(*ast.FuncTypeExpr)
	if len(ft.Params) != 1 || ft.Return.(*ast.NamedType).Name != "__Option" {
		t.Errorf("function type = %+v", ft)
	}
	if r := fn.ReturnType.(*ast.BasicType); r.Name != "litter" || len(r.Args) != 1 {
		t.Errorf("return = %+v", r)
	}
}

func TestGenericDeclarations(t *testing.T) {
	prog := parse(t, `kitty Pair[A, B] { first: A, second: B }
kitty Option[T] {
  Some(value: T)
  None
}
breed Pred[T] = paw(T) bool
groom Option[T] {
  meow get(d T) T { d }
}`)
	if k := prog.Stmts[0].(*ast.KittyStmt); len(k.TypeParams) != 2 || len(k.Fields) != 2 {
		t.Errorf("Pair = %+v", k)
	}
	if k := prog.Stmts[1].(*ast.KittyStmt); len(k.TypeParams) != 1 || !k.IsSum() {
		t.Errorf("Option = %+v", k)
	}
	if b := prog.Stmts[2].(*ast.BreedStmt); len(b.TypeParams) != 1 || b.TypeParams[0].Name != "T" {
		t.Errorf("Pred = %+v", b)
	}
	if l := prog.Stmts[3].(*ast.LearnStmt); len(l.TypeParams) != 1 || l.TypeParams[0].Name != "T" {
		t.Errorf("groom = %+v", l)
	}
}

func TestMethodsTakeNoTypeParameters(t *testing.T) {
	_, errs := parseSource("kitty Box[T] { v: T }\ngroom Box[T] {\n  meow get[U]() T { 1 }\n}")
	if len(errs) == 0 {
		t.Fatal("expected an error")
	}
}

func TestUnknownConstraint(t *testing.T) {
	_, errs := parseSource("meow f[T numeric](x T) T { x }")
	if len(errs) == 0 {
		t.Fatal("expected an error")
	}
}
