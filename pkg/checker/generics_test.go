package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/types"
)

const optionDecls = `kitty Option[T] {
  Some(value: T)
  None
}
kitty Pair[A, B] { first: A, second: B }
meow id[T](x T) T { x }
meow map_option[A, B](o Option[A], f paw(A) B) Option[B] {
  peek(o) {
    Some(x) => Some(f(x)),
    None => None
  }
}
meow unwrap_or[T](o Option[T], default T) T {
  peek(o) {
    Some(x) => x,
    None => default
  }
}
`

func TestGenericInference(t *testing.T) {
	info, errs := check(t, optionDecls+`nyan a = id(1)
nyan b = id("s")
nyan c = Some(1)
nyan d = Pair(1, "x")
nyan e = map_option(Some(1), paw(x) { x + 1 })
nyan f = map_option(Some(1), paw(x) { to_string(x) })
nyan g = unwrap_or(Some(2.5), 0.5)
nyan h = lick([1, 2], paw(x) { x * 2 })
nyan i = lick([1, 2], paw(x) { to_string(x) })
nyan j = curl([1, 2], 0.5, paw(acc, x) { acc + 1.5 })
nyan k = head(["a"])
nyan l = picky([1, 2], paw(x) { x > 1 })
nyan m = None
nyan n = id(head([]))
nyan o = Some(Some(1))
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	want := map[string]string{
		"a": "int", "b": "string", "c": "Option[int]", "d": "Pair[int, string]",
		"e": "Option[int]", "f": "Option[string]", "g": "float",
		"h": "list[int]", "i": "list[string]", "j": "float", "k": "Option[string]",
		"l": "list[int]", "m": "Option[any]", "n": "Option[any]", "o": "Option[Option[int]]",
	}
	for name, w := range want {
		if got := info.VarTypes[name].String(); got != w {
			t.Errorf("%s: got %s, want %s", name, got, w)
		}
	}
}

func TestGenericPatternBindsTheArgument(t *testing.T) {
	_, errs := check(t, optionDecls+`meow f(o Option[int]) string {
  peek(o) {
    Some(n) => n + 1,
    None => 0
  }
}`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "expected string but got int") {
		t.Fatalf("got %v", errs)
	}
	_, errs = check(t, optionDecls+`meow f(o Option[int]) int {
  peek(o) {
    Some(n) => n + 1,
    None => 0
  }
}`)
	if len(errs) > 0 {
		t.Fatalf("unexpected: %v", errs)
	}
}

func TestGenericExhaustiveness(t *testing.T) {
	_, errs := check(t, optionDecls+`meow f(o Option[int]) int {
  peek(o) {
    Some(n) => n
  }
}`)
	if len(errs) == 0 || !strings.Contains(errs[0].Message, "None") {
		t.Fatalf("expected a missing None, got %v", errs)
	}
}

func TestGenericErrors(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"no operators", "meow f[T](a T, b T) bool { a == b }", "cannot use == on T"},
		{"unconstrained order", "meow f[T](a T, b T) bool { a < b }", "[T ordered]"},
		{"comparable is not ordered", "meow f[T comparable](a T, b T) bool { a < b }", "[T ordered]"},
		{"no arithmetic", "meow f[T ordered](a T, b T) T { a + b }", "cannot use + on T"},
		{"ordered ok on ordered", "meow f[T ordered](a T, b T) bool { a >= b }\nnya(f(1, 2))", ""},
		{"comparable ok", "meow f[T comparable](a T, b T) bool { a != b }\nnya(f(\"a\", \"b\"))", ""},
		{"conflicting arguments", "meow f[T](a T, b T) T { a }\nnya(f(1, \"a\"))", "Argument 2: expected int but got string"},
		{"constraint not met", "meow f[T ordered](a T, b T) T { a }\nnya(f([1], [2]))", "T must be ordered"},
		{"list mismatch", "nyan xs litter[string] = [1, 2]", "declared as list[string] but assigned list[int]"},
		{"generic mismatch", "kitty Box[T] { v: T }\nnyan b Box[int] = Box(\"s\")", "declared as Box[int] but assigned Box[string]"},
		{"argument count", "kitty Box[T] { v: T }\nnyan b Box[int, int] = Box(1)", "Box takes 1 type argument(s) but 2 are given"},
		{"not generic", "nyan b int[string] = 1", "int is not a generic type"},
		{"opaque body", "meow f[T](a T) int { a }", "expected int"},
		{"lambda param typed", "meow ap[A](a A, f paw(A) A) A { f(a) }\nnya(ap(1, paw(s) { s + \"x\" }))", "Cannot add int and string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var errs []string
			_, cerrs := check(t, tt.src)
			for _, e := range cerrs {
				errs = append(errs, e.Message)
			}
			joined := strings.Join(errs, "\n")
			if tt.want == "" {
				if joined != "" {
					t.Fatalf("unexpected: %s", joined)
				}
				return
			}
			if !strings.Contains(joined, tt.want) {
				t.Fatalf("got %q, want it to contain %q", joined, tt.want)
			}
		})
	}
}

func TestGradualFallbackIsNeverAnError(t *testing.T) {
	_, errs := check(t, optionDecls+`nyan a = id(head([]))
nyan b int = id(1)
nyan c = unwrap_or(None, 5)
nyan d = map_option(None, paw(x) { x })
nyan e litter[int] = lick([], paw(x) { x })
nyan f Option[int] = None
nyan g litter = [1, 2]
nyan h litter[int] = g
nyan i = id(g)
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected: %v", errs)
	}
}

func TestGenericAliasExpands(t *testing.T) {
	info, errs := check(t, `breed Pred[T] = paw(T) bool
meow keep[T](xs litter[T], ok Pred[T]) litter[T] { picky(xs, ok) }
nyan a = keep([1, 2, 3], paw(n) { n > 1 })
nyan b Pred[int] = paw(n) { n > 1 }
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected: %v", errs)
	}
	if got := info.VarTypes["a"].String(); got != "list[int]" {
		t.Errorf("a: %s", got)
	}
}

func TestMethodsOfGenericTypesSeeTheParameters(t *testing.T) {
	info, errs := check(t, `kitty Box[T] { v: T }
groom Box[T] {
  meow get() T { self.v }
  meow with(x T) Box[T] { Box(x) }
}
nyan b = Box(3)
nyan n = b.get()
nyan c = b.with(9)
nyan s Box[string] = Box("s")
nyan t = s.get()
`)
	if len(errs) > 0 {
		t.Fatalf("unexpected: %v", errs)
	}
	for name, w := range map[string]string{"n": "int", "c": "Box[int]", "t": "string"} {
		if got := info.VarTypes[name].String(); got != w {
			t.Errorf("%s: got %s, want %s", name, got, w)
		}
	}
}

func TestErasedTypesReachTheBackEnds(t *testing.T) {
	info, errs := check(t, optionDecls+`nyan x = id(1)`)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	ft := info.FuncTypes["id"]
	if len(ft.TypeParams) != 1 {
		t.Fatalf("id has no type parameters: %+v", ft)
	}
	for expr, ty := range info.ExprTypes {
		if types.HasVar(ty) {
			t.Errorf("%T still has an unerased type variable: %s", expr, ty)
		}
	}
}
