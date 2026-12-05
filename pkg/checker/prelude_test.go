package checker_test

import (
	"strings"
	"testing"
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
meow half(n int) Result[int, string] {
  sniff (n % 2 != 0) { bring Err("odd") }
  bring Ok(n / 2)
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
	pre := "meow half(n int) Result[int, string] { sniff (n % 2 != 0) { Err(\"odd\") } scratch { Ok(n / 2) } }\n"
	for _, tt := range []struct{ name, src, want string }{
		{"no Err", `nya(peek(half(4)) { Ok(v) => v })`, "does not cover Err(_)"},
		{"no Ok", `nya(peek(half(4)) { Err(e) => 0 })`, "does not cover Ok(_)"},
		{"guarded Ok", `nya(peek(half(4)) { Ok(v) sniff (v > 1) => v, Err(_) => 0 })`, "does not cover Ok(_)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := check(t, pre+tt.src)
			if len(errs) == 0 || !strings.Contains(errs[0].Message, tt.want) {
				t.Fatalf("got %v, want %q", errs, tt.want)
			}
		})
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

func TestFindChecksItsPredicate(t *testing.T) {
	_, errs := check(t, `nyan x = find([1, 2], paw(n) { n })`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "find needs a function that answers bool") {
		t.Fatalf("got %v, want find to refuse a function that does not answer bool", errs)
	}
}
