package mutation_test

import (
	"math"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/mutation"
)

func uintLitOf(t *testing.T, prog *ast.Program) *ast.UIntLit {
	t.Helper()
	vs := prog.Stmts[0].(*ast.VarStmt)
	lit, ok := vs.Value.(*ast.UIntLit)
	if !ok {
		t.Fatalf("value is %T, want a UInt literal", vs.Value)
	}
	return lit
}

// A UInt literal is mutated like an Int one: 0u to 1u, any other to 0u, and
// undone again; the value stays within 0 to 2^64-1.
func TestEnumerateUIntBoundary(t *testing.T) {
	for _, tc := range []struct {
		src    string
		orig   uint64
		want   uint64
		descIn string
	}{
		{"nyan x = 0u", 0, 1, "uint 0→1 at"},
		{"nyan x = 5u", 5, 0, "uint 5→0 at"},
		{"nyan x = 18446744073709551615u", math.MaxUint64, 0, "uint 18446744073709551615→0 at"},
	} {
		prog := parse(t, tc.src)
		lit := uintLitOf(t, prog)
		var ms []mutation.Mutant
		for _, m := range mutation.Enumerate(prog) {
			if m.Kind == mutation.IntBoundary {
				ms = append(ms, m)
			}
		}
		if len(ms) != 1 {
			t.Fatalf("%s: %d boundary mutants, want 1", tc.src, len(ms))
		}
		m := ms[0]
		if !strings.Contains(m.Description, tc.descIn) {
			t.Errorf("description %q lacks %q", m.Description, tc.descIn)
		}
		m.Apply()
		if lit.Value != tc.want {
			t.Errorf("%s: applied to %d, want %d", tc.src, lit.Value, tc.want)
		}
		m.Undo()
		if lit.Value != tc.orig {
			t.Errorf("%s: undone to %d, want %d", tc.src, lit.Value, tc.orig)
		}
	}
}

// The schema carries the mutated UInt literal, not the original.
func TestBuildSchemaHoldsTheMutatedUIntLiteral(t *testing.T) {
	prog := parse(t, "nyan x = 5u")
	lit := uintLitOf(t, prog)
	ms := mutation.Enumerate(prog)
	schema := mutation.BuildSchema(prog, ms)
	entries := schema[lit]
	if len(entries) != 1 {
		t.Fatalf("schema has %d entries for the literal, want 1", len(entries))
	}
	got, ok := entries[0].Expr.(*ast.UIntLit)
	if !ok || got.Value != 0 {
		t.Errorf("schema entry is %#v, want a UInt literal 0u", entries[0].Expr)
	}
	if lit.Value != 5 {
		t.Errorf("the program was left at %d", lit.Value)
	}
}
