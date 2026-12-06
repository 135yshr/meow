package whisker_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/prelude"
	"github.com/135yshr/meow/pkg/whisker"
)

func TestGenericFunctionDeclaration(t *testing.T) {
	prog := parseWsk(t, "fn mapOption[A, B](o Option[A], f fn(A) B) Option[B] { o }\nfn maxOf[T ordered](a T, b T) T { a }\n")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	if len(fn.TypeParams) != 2 || fn.TypeParams[0].Name != "A" || fn.TypeParams[1].Name != "B" {
		t.Fatalf("type params = %+v", fn.TypeParams)
	}
	o := fn.Params[0].TypeAnn.(*ast.NamedType)
	if o.Name != prelude.Option || len(o.Args) != 1 || o.Args[0].(*ast.NamedType).Name != "A" {
		t.Errorf("o = %+v", o)
	}
	f := fn.Params[1].TypeAnn.(*ast.FuncTypeExpr)
	if len(f.Params) != 1 || f.Return.(*ast.NamedType).Name != "B" {
		t.Errorf("f = %+v", f)
	}
	if mx := prog.Stmts[1].(*ast.FuncStmt); mx.TypeParams[0].Constraint != "ordered" {
		t.Errorf("max_of = %+v", mx.TypeParams)
	}
}

func TestGenericTypeDeclarations(t *testing.T) {
	prog := parseWsk(t, `type Option[T] struct {
  Some(value T)
  None
}
type Pair[A, B] struct { first A, second B }
type Pred[T] = fn(T) Bool
fn (o Option[T]) or(d T) T { d }
`)
	if k := prog.Stmts[0].(*ast.KittyStmt); len(k.TypeParams) != 1 || !k.IsSum() {
		t.Errorf("Option = %+v", k)
	}
	if k := prog.Stmts[1].(*ast.KittyStmt); len(k.TypeParams) != 2 || len(k.Fields) != 2 {
		t.Errorf("Pair = %+v", k)
	}
	if b := prog.Stmts[2].(*ast.BreedStmt); len(b.TypeParams) != 1 {
		t.Errorf("Pred = %+v", b)
	}
	if l := prog.Stmts[3].(*ast.LearnStmt); len(l.TypeParams) != 1 || l.TypeParams[0].Name != "T" || l.TypeName != "Option" {
		t.Errorf("method = %+v", l)
	}
}

func TestNestedTypeArguments(t *testing.T) {
	prog := parseWsk(t, "fn f(xs List[Option[Int]], d Dict[List[String]]) List[Int] { [] }\nys List[Int] := []\n")
	fn := prog.Stmts[0].(*ast.FuncStmt)
	xs := fn.Params[0].TypeAnn.(*ast.BasicType)
	if xs.Name != "litter" || xs.Args[0].(*ast.NamedType).Args[0].(*ast.BasicType).Name != "int" {
		t.Errorf("xs = %+v", xs)
	}
	d := fn.Params[1].TypeAnn.(*ast.BasicType)
	if d.Name != "basket" || d.Args[0].(*ast.BasicType).Name != "litter" {
		t.Errorf("d = %+v", d)
	}
	if v := prog.Stmts[1].(*ast.VarStmt); v.TypeAnn.(*ast.BasicType).Args == nil {
		t.Errorf("ys has no type argument: %+v", v.TypeAnn)
	}
}

func TestMethodsTakeNoTypeParameters(t *testing.T) {
	for _, src := range []string{
		"type B[T] struct { v T }\nfn (b B[T]) get[U]() T { b.v }\n",
		"fn f[T numeric](x T) T { x }\n",
		"fn f[](x Int) Int { x }\n",
	} {
		if _, errs := whisker.Parse(src, "p.wsk"); len(errs) == 0 {
			t.Errorf("%q: expected an error", src)
		}
	}
}
