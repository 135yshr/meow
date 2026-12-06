package checker_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/whisker"
)

// wskErrs checks Whisker source and says what the checker reported, one error
// to a line. A source that does not parse fails the test.
func wskErrs(t *testing.T, src string) string {
	t.Helper()
	prog, perrs := whisker.Parse(src, "t.wsk")
	if len(perrs) > 0 {
		t.Fatalf("parse: %v\n%s", perrs, src)
	}
	_, errs := checker.NewWithDialect(dialect.Whisker).Check(prog)
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Error() + "\n")
	}
	return b.String()
}

const wskKinds = `type ParseError struct {
  Empty
  BadDigit(ch string)
}
type LookupError struct {
  NotFound
}
`

func TestResultTypesAreAccepted(t *testing.T) {
	for name, src := range map[string]string{
		"error":                    "fn f(b Int) Result[Int, String] {\n  return Ok(b)\n}\n",
		"a function type":          "fn parse(s String) Result[Int, String] {\n  return Ok(1)\n}\nf fn(String) Result[Int, String] := parse\nprint(unwrapOr(f(\"a\"), 0))\n",
		"a function over a record": "type Box struct { n Int }\nfn get(b Box) Result[Int, String] {\n  if b.n == 0 { return Err(\"empty\") }\n  return Ok(b.n)\n}\nfn use(b Box) Result[Int, String] {\n  return Ok(get(b)? + 1)\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestAResultIsNeverLifted(t *testing.T) {
	got := wskErrs(t, "fn f() Result[Int, String] {\n  return 1\n}\n")
	if !strings.Contains(got, "Return type mismatch") {
		t.Errorf("errors = %q, want a plain int refused where a Result is declared", got)
	}
}

func TestTryNeedsAResultOfAMatchingErrorInAResultFunction(t *testing.T) {
	pre := "fn parse(s String) Result[Int, String] {\n  return Ok(1)\n}\n"
	for name, tt := range map[string]struct{ src, want string }{
		"another error type": {pre + "fn g() Result[Int, Int] {\n  return Ok(parse(\"a\")? + 1)\n}\n", "has to be assignable to the error type"},
		"not a result":       {"fn g() Result[Int, String] {\n  x := 1\n  return Ok(x?)\n}\n", "? takes a Result"},
		"outside a result":   {pre + "fn g() Int {\n  return parse(\"a\")?\n}\n", "declare its result type as Result[T, E]"},
	} {
		got := wskErrs(t, tt.src)
		if !strings.Contains(got, tt.want) {
			t.Errorf("%s: errors = %q, want %q", name, got, tt.want)
		}
	}
}

func TestAResultStatementMustBeHandled(t *testing.T) {
	got := wskErrs(t, "fn parse(s String) Result[Int, String] {\n  return Ok(1)\n}\nfn g() Int {\n  parse(\"a\")\n  return 1\n}\n")
	if got == "" {
		t.Error("an unhandled Result statement was accepted")
	}
}

// A function with no declared result gives unit, and so does a call of it.
func TestAFunctionWithNoResultTypeGivesUnit(t *testing.T) {
	info, errs := check(t, "meow quiet() {\n  nyan x = 1\n}\nnyan r = quiet()\nnyan u = ()\nnyan same = r == u\n")
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got := info.VarTypes["r"].String(); got != "unit" {
		t.Errorf("a call of quiet has type %s, want unit", got)
	}
	if got := checkErrors(t, "meow quiet() {\n  nyan x = 1\n}\nnyan n int = quiet()\n"); !strings.Contains(got, "declared as int") {
		t.Errorf("a unit is not an int: %q", got)
	}
	if got := checkErrors(t, "meow f() {\n  bring 1\n}\n"); !strings.Contains(got, "no return type") {
		t.Errorf("returning a value from a function with no result type: %q", got)
	}
}

// get answers with an Option.
func TestGetGivesAnOptionOfTheBasket(t *testing.T) {
	info, errs := check(t, "nyan m = {\"a\": 1}\nnyan o = snag(m, \"a\")\nnyan n int = settle(o, 0)\n")
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got := info.VarTypes["o"].String(); !strings.HasPrefix(got, "Option") {
		t.Errorf("get gives %s, want an Option", got)
	}
}

func TestATryWhereOrderCannotBeKeptIsRefused(t *testing.T) {
	pre := "fn ok(b Bool) Result[Bool, String] {\n  return Ok(b)\n}\n"
	for name, src := range map[string]string{
		"right of &&": pre + "fn g(a Bool) Result[Bool, String] {\n  return Ok(a && ok(true)?)\n}\n",
		"right of ||": pre + "fn g(a Bool) Result[Bool, String] {\n  return Ok(a || ok(true)?)\n}\n",
	} {
		if got := wskErrs(t, src); !strings.Contains(got, "? cannot be used here") {
			t.Errorf("%s: errors = %q", name, got)
		}
	}
}

func TestAnErrorTypeIsCoveredThroughTheResultThatHoldsIt(t *testing.T) {
	pre := "kitty P { A, B }\nmeow f(r landing[int, P]) int {\n  peek(r) { %s }\n}\n"
	if _, errs := check(t, fmt.Sprintf(pre, "landed(n) => n, tumbled(A) => 1, tumbled(B) => 2")); len(errs) > 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
	_, errs := check(t, fmt.Sprintf(pre, "landed(n) => n, tumbled(A) => 1"))
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "does not cover") {
		t.Errorf("got %v, want the missing variant reported", errs)
	}
}
