package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

func TestOptionAndResultAreDeclaredWithoutDeclaringThem(t *testing.T) {
	info, errs := check(t, `
nyan a Option[int] = Some(1)
nyan b = None
nyan c = Ok(1)
nyan d Result[int, string] = Err("no")
nyan e = head([1, 2])
nyan f = find(["a"], paw(s) { s == "a" })
nyan g = unwrap_or(head([1]), 0)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	want := map[string]string{
		"a": "Option[int]", "b": "Option[any]", "c": "Result[int, any]", "d": "Result[int, string]",
		"e": "Option[int]", "f": "Option[string]", "g": "int",
	}
	for name, w := range want {
		if got := info.VarTypes[name].String(); got != w {
			t.Errorf("%s: got %s, want %s", name, got, w)
		}
	}
}

func TestOptionMatchMustBeExhaustive(t *testing.T) {
	_, errs := check(t, `nya(peek(head([1])) { Some(x) => x })`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "does not cover None") {
		t.Fatalf("got %v, want a peek that misses None", errs)
	}
	if _, errs := check(t, `nya(peek(head([1])) { Some(x) => x, None => 0 })`); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestResultWithAnotherErrorTypeIsAnOrdinarySum(t *testing.T) {
	_, errs := check(t, `
meow f(r Result[int, string]) string {
  bring peek(r) { Ok(n) => "n", Err(why) => why }
}
nya(f(Ok(1)))
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	_, errs = check(t, `
meow f(r Result[int, string]) string {
  bring peek(r) { Ok(n) => "n" }
}
`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "does not cover Err(_)") {
		t.Fatalf("got %v, want a peek that misses Err", errs)
	}
}

const failable = `
meow half(n int) int | furball {
  sniff (n % 2 != 0) { bring hiss("odd") }
  bring n / 2
}
`

func TestOkAndErrTakeAResultApart(t *testing.T) {
	_, errs := check(t, failable+`
nya(peek(half(4)) { Ok(v) => v + 1, Err(e) => 0 })
nya(peek(half(4)) { Ok(v) sniff (v > 1) => 1, Ok(v) => 0, Err(_) => -1 })
nya(peek(half(4)) { Ok(v) => v, _ => 0 })
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestOkAndErrBindTheTypeOfWhatTheyHold(t *testing.T) {
	_, errs := check(t, failable+`
nya(peek(half(4)) { Ok(v) => v + "x", Err(_) => "" })
`)
	if len(errs) == 0 {
		t.Fatal("v is an int, so adding a string to it is an error")
	}
}

func TestOkAndErrMustCoverAResult(t *testing.T) {
	for _, tt := range []struct{ name, src, want string }{
		{"no Err", `nya(peek(half(4)) { Ok(v) => v })`, "does not cover Err(_)"},
		{"no Ok", `nya(peek(half(4)) { Err(e) => 0 })`, "does not cover Ok(_)"},
		{"guarded Ok", `nya(peek(half(4)) { Ok(v) sniff (v > 1) => v, Err(_) => 0 })`, "does not cover Ok(_)"},
		{"another variant", `nya(peek(half(4)) { Ok(v) => v, Some(x) => 1, _ => 0 })`, "Some can never match a value of type int | furball"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, failable+tt.src)
			if len(errs) == 0 || !strings.Contains(errs[0].Message, tt.want) {
				t.Fatalf("got %v, want %q", errs, tt.want)
			}
		})
	}
}

func TestAResultIsStillNotAValueUntilHandled(t *testing.T) {
	_, errs := check(t, failable+`nya(peek(half(4)) { 4 => 1, _ => 0 })`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "may fail") {
		t.Fatalf("got %v, want a result refused as a value", errs)
	}
}

func TestOkAndErrAreWhatAFailableFunctionReturns(t *testing.T) {
	info, errs := check(t, `
meow half(n int) int | furball {
  sniff (n % 2 != 0) { bring Err("odd") }
  bring Ok(n / 2)
}
meow viaIf(n int) int | furball {
  sniff (n > 0) { Ok(n) } scratch { Err(Bad(n)) }
}
kitty BadInput { Bad(n: int) }
meow third(n int) Result[int, furball] { bring Ok(n) }
nyan x = half(2)
nyan y = third(1)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	for _, name := range []string{"x", "y"} {
		r, ok := info.VarTypes[name].(types.ResultType)
		if !ok || r.Value.String() != "int" {
			t.Errorf("%s: got %v, want int | furball", name, info.VarTypes[name])
		}
	}
}

func TestOkAndErrReturnsAreChecked(t *testing.T) {
	for _, tt := range []struct{ name, src, want string }{
		{"wrong value", `meow f() int | furball { bring Ok("x") }`, "Return type mismatch: expected int but got string"},
		{"no value on success", `meow f() furball { bring Ok(1) }`, "returns no value on success"},
		{"a count that is not one", `meow f() int | furball { bring Ok(1, 2) }`, "Ok expects 1 fields but got 2"},
		{"an int is no failure", `meow f() int | furball { bring Err(3) }`, "cannot make a failure from int"},
		{"a result is no value", failable + `meow f() int | furball { bring Ok(half(2)) }`, "Ok holds a value"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, tt.src)
			if len(errs) == 0 || !strings.Contains(errs[0].Message, tt.want) {
				t.Fatalf("got %v, want %q", errs, tt.want)
			}
		})
	}
}

func TestOkOutsideAFailableFunctionIsAVariant(t *testing.T) {
	_, errs := check(t, `meow f() int { bring Ok(1) }`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "Return type mismatch") {
		t.Fatalf("got %v, want Ok(1) to be a Result and not an int", errs)
	}
}

func TestTryDoesNotTakeAResultWithAnotherErrorTypeApart(t *testing.T) {
	_, errs := check(t, `
meow g(r Result[int, string]) int | furball {
  bring r? + 1
}
`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "Result with an error type of its own") {
		t.Fatalf("got %v, want ? refused with a pointer to peek", errs)
	}
}

func TestResultOfFurballIsTheResultType(t *testing.T) {
	_, errs := check(t, `
meow f(n int) Result[int, furball] { bring Ok(n) }
meow g(n int) int | furball { bring f(n)? }
meow h(n int) int { bring f(n) ~> 0 }
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestAProgramMayTakeOverTheNamesOfThePrelude(t *testing.T) {
	for _, tt := range []struct{ name, src string }{
		{"own Option", "kitty Option { Some(value), None }\nnya(peek(Some(1)) { Some(x) => x, None => 0 })"},
		{"own generic Option", "kitty Option[T] { Some(value: T), None }\nnyan o Option[int] = Some(1)"},
		{"own Result", "kitty Result { Ok(n: int), Err(why: string) }\nnya(peek(Ok(1)) { Ok(n) => n, Err(w) => 0 })"},
		{"own Ok variant", "kitty Status { Ok, Failed }\nnya(peek(Ok) { Ok => 1, Failed => 0 })"},
		{"own struct named Result", "kitty Result { code: int }\nnya(Result(1).code)"},
		{"head with Option shadowed", "kitty Option { Some(value), None }\nnya(peek(head([1])) { Some(x) => x, None => 0 })"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, errs := check(t, tt.src); len(errs) > 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
		})
	}
}

func TestResultShadowedByTheProgramIsNotTheFailureType(t *testing.T) {
	// The program's own Result[T, E] is just a sum: Ok(x) is its variant, even
	// in a function that may fail.
	_, errs := check(t, `
kitty Result[T, E] { Ok(value: T), Err(error: E) }
meow f() int | furball { bring Ok(1) }
`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "Return type mismatch") {
		t.Fatalf("got %v, want Ok to be the program's own variant", errs)
	}
}

func TestFindChecksItsPredicate(t *testing.T) {
	_, errs := check(t, `nyan x = find([1, 2], paw(n) { n })`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "find needs a function that answers bool") {
		t.Fatalf("got %v, want find to refuse a function that does not answer bool", errs)
	}
}
