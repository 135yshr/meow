package parser_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/ast"
)

func TestSumKittyVariants(t *testing.T) {
	prog := parse(t, `kitty Shape {
  Circle(radius: float),
  Rect(w, h: float)
  Dot
}`)
	ks, ok := prog.Stmts[0].(*ast.KittyStmt)
	if !ok {
		t.Fatalf("expected KittyStmt, got %T", prog.Stmts[0])
	}
	if !ks.IsSum() || len(ks.Fields) != 0 {
		t.Fatalf("expected a sum kitty with no fields, got %+v", ks)
	}
	want := []struct {
		name   string
		fields int
	}{{"Circle", 1}, {"Rect", 2}, {"Dot", 0}}
	if len(ks.Variants) != len(want) {
		t.Fatalf("expected %d variants, got %d", len(want), len(ks.Variants))
	}
	for i, w := range want {
		v := ks.Variants[i]
		if v.Name != w.name || len(v.Fields) != w.fields {
			t.Errorf("variant %d: got %s with %d fields, want %s with %d", i, v.Name, len(v.Fields), w.name, w.fields)
		}
	}
	if ks.Variants[0].Fields[0].TypeAnn == nil {
		t.Error("Circle's radius should keep its type")
	}
	// A field type is written per field, as in a kitty: w has none.
	if ks.Variants[1].Fields[0].TypeAnn != nil {
		t.Error("Rect's w was written without a type")
	}
}

func TestStructKittyStillParses(t *testing.T) {
	prog := parse(t, `kitty Cat { name: string, age: int }
kitty Empty {}`)
	for _, st := range prog.Stmts {
		if ks := st.(*ast.KittyStmt); ks.IsSum() {
			t.Errorf("%s should be a struct kitty", ks.Name)
		}
	}
}

func TestConstructorPatternWithGuard(t *testing.T) {
	prog := parse(t, `nya(peek(o) {
  caught(Pair(x, _)) sniff (x > 0) => x,
  caught(0) => 0,
  limit(3) => 1,
  missed => 2
})`)
	call := prog.Stmts[0].(*ast.ExprStmt).Expr.(*ast.CallExpr)
	m := call.Args[0].(*ast.MatchExpr)
	if len(m.Arms) != 4 {
		t.Fatalf("expected 4 arms, got %d", len(m.Arms))
	}

	first, ok := m.Arms[0].Pattern.(*ast.ConstructorPattern)
	if !ok || first.Name != "__Some" || len(first.Args) != 1 {
		t.Fatalf("arm 0: expected Some(...), got %#v", m.Arms[0].Pattern)
	}
	inner, ok := first.Args[0].(*ast.ConstructorPattern)
	if !ok || inner.Name != "Pair" {
		t.Fatalf("expected nested Pair pattern, got %#v", first.Args[0])
	}
	if _, ok := inner.Args[0].(*ast.BindPattern); !ok {
		t.Errorf("x inside a constructor should bind, got %T", inner.Args[0])
	}
	if _, ok := inner.Args[1].(*ast.WildcardPattern); !ok {
		t.Errorf("_ inside a constructor should be a wildcard, got %T", inner.Args[1])
	}
	if m.Arms[0].Guard == nil {
		t.Error("arm 0 should have a guard")
	}
	if names := ast.PatternBindings(m.Arms[0].Pattern); len(names) != 1 || names[0].Name != "x" {
		t.Errorf("expected bindings [x], got %v", names)
	}

	if lit, ok := m.Arms[1].Pattern.(*ast.ConstructorPattern).Args[0].(*ast.LiteralPattern); !ok {
		t.Errorf("a literal inside a constructor is compared, got %T", lit)
	}
	// A lower-case call computes a value to compare against, as before.
	if _, ok := m.Arms[2].Pattern.(*ast.LiteralPattern); !ok {
		t.Errorf("limit(3) should stay a literal pattern, got %T", m.Arms[2].Pattern)
	}
	// A bare constructor compares the subject with that value.
	if _, ok := m.Arms[3].Pattern.(*ast.LiteralPattern); !ok {
		t.Errorf("None should be a literal pattern, got %T", m.Arms[3].Pattern)
	}
	if m.Arms[3].Guard != nil {
		t.Error("arm 3 has no guard")
	}
}
