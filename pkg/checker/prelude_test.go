package checker_test

import (
	"strings"
	"testing"
)

func TestOptionAndResultAreDeclaredWithoutDeclaringThem(t *testing.T) {
	info, errs := check(t, `
nyan a hunt[int] = caught(1)
nyan b = missed
nyan c = landed(1)
nyan d landing[int, string] = tumbled("no")
nyan e = head([1, 2])
nyan f = stalk(["a"], paw(s) { s == "a" })
nyan g = settle(head([1]), 0)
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
	_, errs := check(t, `nya(peek(head([1])) { caught(x) => x })`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "does not cover missed") {
		t.Fatalf("got %v, want a peek that misses missed", errs)
	}
	if _, errs := check(t, `nya(peek(head([1])) { caught(x) => x, missed => 0 })`); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestResultWithAnotherErrorTypeIsAnOrdinarySum(t *testing.T) {
	_, errs := check(t, `
meow f(r landing[int, string]) string {
  bring peek(r) { landed(n) => "n", tumbled(why) => why }
}
nya(f(landed(1)))
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	_, errs = check(t, `
meow f(r landing[int, string]) string {
  bring peek(r) { landed(n) => "n" }
}
`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "does not cover tumbled(_)") {
		t.Fatalf("got %v, want a peek that misses tumbled", errs)
	}
}

const failable = `
meow half(n int) landing[int, string] {
  sniff (n % 2 != 0) { bring tumbled("odd") }
  bring landed(n / 2)
}
`

func TestOkAndErrTakeAResultApart(t *testing.T) {
	_, errs := check(t, failable+`
nya(peek(half(4)) { landed(v) => v + 1, tumbled(e) => 0 })
nya(peek(half(4)) { landed(v) sniff (v > 1) => 1, landed(v) => 0, tumbled(_) => -1 })
nya(peek(half(4)) { landed(v) => v, _ => 0 })
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestOkAndErrBindTheTypeOfWhatTheyHold(t *testing.T) {
	_, errs := check(t, failable+`
nya(peek(half(4)) { landed(v) => v + "x", tumbled(_) => "" })
`)
	if len(errs) == 0 {
		t.Fatal("v is an int, so adding a string to it is an error")
	}
}

func TestOkAndErrMustCoverAResult(t *testing.T) {
	pre := "meow half(n int) landing[int, string] { sniff (n % 2 != 0) { tumbled(\"odd\") } scratch { landed(n / 2) } }\n"
	for _, tt := range []struct{ name, src, want string }{
		{"no tumbled", `nya(peek(half(4)) { landed(v) => v })`, "does not cover tumbled(_)"},
		{"no landed", `nya(peek(half(4)) { tumbled(e) => 0 })`, "does not cover landed(_)"},
		{"guarded landed", `nya(peek(half(4)) { landed(v) sniff (v > 1) => v, tumbled(_) => 0 })`, "does not cover landed(_)"},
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
		{"head beside an own Option", "kitty Option { Some(value), None }\nnya(peek(head([1])) { caught(x) => x, missed => 0 })"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, errs := check(t, tt.src); len(errs) > 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
		})
	}
}

func TestStalkChecksItsPredicate(t *testing.T) {
	_, errs := check(t, `nyan x = stalk([1, 2], paw(n) { n })`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "stalk needs a function that answers bool") {
		t.Fatalf("got %v, want stalk to refuse a function that does not answer bool", errs)
	}
}
