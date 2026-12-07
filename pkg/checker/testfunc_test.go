package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// testFileErrs checks meow src as a test file and joins the errors.
func testFileErrs(t *testing.T, src string) string {
	t.Helper()
	prog, perrs := parser.New(lexer.New(src, "t_test.nyan").Tokens()).Parse()
	if len(perrs) > 0 {
		t.Fatalf("parse: %v\n%s", perrs, src)
	}
	_, errs := checker.NewWithDialect(dialect.Meow, checker.WithTestFile()).Check(prog)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

// A test function states what it checks with judge and gives nothing
// back, so a type written for its result is refused.
func TestATestFunctionMayNotWriteAReturnType(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"test", "meow test_eq() bool {\n  1 == 2\n}\n", "test function test_eq returns nothing: state what it checks with judge, nya~"},
		{"prop", "meow prop_small(n int) bool {\n  n != n\n}\n", "property function prop_small returns nothing: state what it checks with judge, nya~"},
		{"fuzz", "meow fuzz_x(n int) bool {\n  n != n\n}\n", "fuzz function fuzz_x returns nothing: state what it checks with judge, nya~"},
		{"catwalk", "meow catwalk_x() bool {\n  yarn\n}\n", "catwalk function catwalk_x returns nothing: state what it checks with judge, nya~"},
		// Unit is a type written for the result too.
		{"unit", "meow test_u() unit {\n  judge(yarn)\n}\n", "test function test_u returns nothing"},
	}
	for _, tt := range tests {
		t.Run("meow/"+tt.name, func(t *testing.T) {
			got := testFileErrs(t, tt.src)
			if !strings.Contains(got, tt.want) {
				t.Errorf("errors %q, want %q", got, tt.want)
			}
			if strings.Count(got, "returns nothing") != 1 {
				t.Errorf("errors %q, want the one mistake reported once", got)
			}
		})
	}
}

// The error is at the return type.
func TestTheReturnTypeIsWhereTheErrorPoints(t *testing.T) {
	got := testFileErrs(t, "meow test_eq() bool {\n  1 == 2\n}\n")
	if !strings.Contains(got, ":1:16:") {
		t.Errorf("errors %q, want the position of bool (1:16)", got)
	}
}

// Only a test function is held to it: a name that merely begins like one is
// not, nor is a test-named function in a program that is not a test file.
func TestOtherFunctionsMayWriteAReturnType(t *testing.T) {
	if got := testFileErrs(t, "meow helper() bool {\n  yarn\n}\nmeow tests() int {\n  1\n}\n"); got != "" {
		t.Errorf("meow: errors %q, want none", got)
	}
	if got := checkErrors(t, "meow test_eq() bool {\n  yarn\n}\n"); got != "" {
		t.Errorf("outside a test file: errors %q, want none", got)
	}
}

// Without a written type, a last value that is not used is found as before.
func TestATestFunctionWithoutAReturnTypeKeepsTheUnusedValueError(t *testing.T) {
	got := testFileErrs(t, "meow test_eq() {\n  1 == 2\n}\n")
	if !strings.Contains(got, "this bool is never used") || strings.Contains(got, "returns nothing") {
		t.Errorf("errors %q, want only the unused-value error", got)
	}
	if got := testFileErrs(t, "meow test_ok() {\n  judge(1 == 1)\n}\n"); got != "" {
		t.Errorf("errors %q, want none", got)
	}
}
