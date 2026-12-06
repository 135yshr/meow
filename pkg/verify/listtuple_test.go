package verify_test

import (
	"errors"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/135yshr/meow/pkg/verify"
)

// mustTranslate translates fn and fails on an error.
func mustTranslate(t *testing.T, src, fn string) *verify.Verification {
	t.Helper()
	v, err := translate(t, src, fn)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// wantScript checks that every obligation's script holds each of parts.
func wantScript(t *testing.T, v *verify.Verification, parts ...string) {
	t.Helper()
	s := script(v)
	for _, p := range parts {
		if !strings.Contains(s, p) {
			t.Errorf("want %q in:\n%s", p, s)
		}
	}
}

// solveWith runs the verification through z3 when it is installed, and skips
// otherwise.
func solveWith(t *testing.T, v *verify.Verification) verify.Report {
	t.Helper()
	z3, err := exec.LookPath("z3")
	if err != nil {
		t.Skip("z3 is not installed")
	}
	rep, err := verify.Run(v, z3, 20*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

const orderSrc = `meow order(a int, b int) (int, int)
  vow prey == (a, b) || prey == (b, a)
{
  sniff (a <= b) {
    (a, b)
  } scratch {
    (b, a)
  }
}
`

// A tuple is its elements, one symbol each: the returned tuple is defined
// element by element, and two tuples are equal when their elements are.
func TestATupleIsItsElements(t *testing.T) {
	v := mustTranslate(t, orderSrc, "order")
	wantScript(t, v,
		"(set-logic QF_BV)",
		"(define-fun result.0 () (_ BitVec 64) (ite (bvsle a b) a b))",
		"(define-fun result.1 () (_ BitVec 64) (ite (bvsle a b) b a))",
		"(not (or (and (= result.0 a) (= result.1 b)) (and (= result.0 b) (= result.1 a))))",
	)
	golden(t, "order", script(v))
	if rep := solveWith(t, v); rep.Status != verify.Proved {
		t.Errorf("order should be proved: %+v", rep)
	}
}

const pickSrc = `meow pick(p (int, bool)) int
  beg p != (0, yarn)
  vow peek(p) { (n, yarn) => prey == n && prey != 0, _ => prey == 0 }
{
  nyan (n, flag) = p
  sniff (flag) {
    n
  } scratch {
    0
  }
}
`

// A tuple parameter is a symbol per element, a tuple binding names them, and a
// tuple pattern tests and names them.
func TestATupleParameterBindingAndPattern(t *testing.T) {
	v := mustTranslate(t, pickSrc, "pick")
	wantScript(t, v,
		"(declare-const p.0 (_ BitVec 64))",
		"(declare-const p.1 Bool)",
		"(assert (not (and (= p.0 (_ bv0 64)) (= p.1 true))))",
	)
	if len(v.Params) != 2 || v.Params[0].Name != "p" || v.Params[1].Name != "p" {
		t.Errorf("params %+v", v.Params)
	}
	if rep := solveWith(t, v); rep.Status != verify.Proved {
		t.Errorf("pick should be proved: %+v", rep)
	}
}

// A counterexample puts a tuple parameter back together.
func TestACounterexampleShowsATupleWhole(t *testing.T) {
	v := mustTranslate(t, `meow pick(p (int, bool)) int
  vow prey != 0
{
  nyan (n, flag) = p
  sniff (flag) {
    n
  } scratch {
    1
  }
}
`, "pick")
	rep := solveWith(t, v)
	if rep.Status != verify.Counterexample || !regexp.MustCompile(`^p = \(0, true\)$`).MatchString(rep.Detail) {
		t.Errorf("want p = (0, true), got %+v", rep)
	}
}

const max0Src = `meow max0(xs litter[int]) int
  vow prey >= 0
{
  peek(xs) {
    [] => 0,
    [x, ..rest] => larger(x, max0(rest))
  }
}

meow larger(a int, b int) int
  vow prey >= a && prey >= b
{
  sniff (a > b) {
    a
  } scratch {
    b
  }
}
`

// A list is an algebraic datatype; a list pattern tests its constructors and
// names what it takes off with the selectors. The arms cover every list, as the
// checker made sure, so the last is what is left when the others do not match.
//
// A call of the function itself on the rest of a list it takes apart is
// replaced by its own contract, as any call is: the list is shorter, so this is
// a proof by induction on its length.
func TestAListPatternAndRecursionOnTheRest(t *testing.T) {
	for name, src := range map[string]string{
		"meow":    max0Src,
		"whisker": "fn max0(xs List[Int]) Int\n  ensures result >= 0\n{\n  match xs {\n    [] => 0,\n    [x, ..rest] => larger(x, max0(rest))\n  }\n}\n\nfn larger(a Int, b Int) Int\n  ensures result >= a && result >= b\n{\n  if a > b { a } else { b }\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			v := mustTranslate(t, src, "max0")
			wantScript(t, v,
				"(set-logic ALL)",
				"(declare-datatypes ((List_bv64 0)) (((nil_List_bv64) (cons_List_bv64 (hd_List_bv64 (_ BitVec 64)) (tl_List_bv64 List_bv64)))))",
				"(declare-const xs List_bv64)",
				"(define-fun max0_xs_1 () List_bv64 (tl_List_bv64 xs))",
				"(ite ((_ is nil_List_bv64) xs) (_ bv0 64) larger_result_1)",
			)
			if len(v.Calls) != 1 || v.Calls[0] != "larger" {
				t.Errorf("calls %v: the function's own contract is not a callee's", v.Calls)
			}
			if name == "meow" {
				golden(t, "max0", script(v))
			}
			if rep := solveWith(t, v); rep.Status != verify.Proved {
				t.Errorf("max0 should be proved: %+v", rep)
			}
		})
	}
}

// A pattern of an exact length tests that the list ends there, and patterns
// nest.
func TestListPatternsOfEachShape(t *testing.T) {
	v := mustTranslate(t, `meow two(xs litter[int]) int
  vow prey >= 0
{
  peek(xs) {
    [a, b] sniff (a >= 0 && b >= 0) => a * 0 + 1,
    [0, .._] => 2,
    _ => 0
  }
}
`, "two")
	wantScript(t, v,
		"((_ is cons_List_bv64) xs)",
		"((_ is cons_List_bv64) (tl_List_bv64 xs))",
		"((_ is nil_List_bv64) (tl_List_bv64 (tl_List_bv64 xs)))",
		"(bvsge (hd_List_bv64 xs) (_ bv0 64))",
		"(= (hd_List_bv64 xs) (_ bv0 64))",
	)
	if rep := solveWith(t, v); rep.Status != verify.Proved {
		t.Errorf("two should be proved: %+v", rep)
	}
}

// A list literal is built from its constructors, and two lists are equal as
// values.
func TestAListLiteral(t *testing.T) {
	v := mustTranslate(t, `meow wrap(x int) litter[int]
  vow prey != []
  vow prey == [x]
{
  [x]
}
`, "wrap")
	wantScript(t, v,
		"(define-fun result () List_bv64 (cons_List_bv64 x nil_List_bv64))",
		"(not (not (= result nil_List_bv64)))",
		"(not (= result (cons_List_bv64 x nil_List_bv64)))",
	)
	if rep := solveWith(t, v); rep.Status != verify.Proved {
		t.Errorf("wrap should be proved: %+v", rep)
	}
}

// A counterexample shows a list parameter as a list.
func TestACounterexampleShowsAList(t *testing.T) {
	v := mustTranslate(t, `meow first(xs litter[int]) int
  vow prey > 0
{
  peek(xs) {
    [] => 1,
    [x, .._] => x
  }
}
`, "first")
	rep := solveWith(t, v)
	if rep.Status != verify.Counterexample || !regexp.MustCompile(`^xs = \[-?\d+(, -?\d+)*\]$`).MatchString(rep.Detail) {
		t.Errorf("want xs = [n, ...], got %+v", rep)
	}
}

// Recursion is replaced by the function's contract only where the list is
// shorter: the rest a list pattern took at least one element off the same
// parameter. Anything else is refused, as before.
func TestRecursionThatIsNotOnTheRestIsRefused(t *testing.T) {
	cases := map[string]string{
		"same list":   "meow f(xs litter[int]) int\n  vow prey >= 0\n{\n  peek(xs) {\n    [] => 0,\n    [_, .._] => f(xs)\n  }\n}\n",
		"no element":  "meow f(xs litter[int]) int\n  vow prey >= 0\n{\n  peek(xs) {\n    [..rest] => 0\n  }\n}\nmeow g(xs litter[int]) int\n  vow prey >= 0\n{\n  peek(xs) {\n    [] => 0,\n    [..rest] => g(rest)\n  }\n}\n",
		"other param": "meow f(xs litter[int], ys litter[int]) int\n  vow prey >= 0\n{\n  peek(xs) {\n    [] => 0,\n    [_, ..rest] => f(ys, rest)\n  }\n}\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			fn := "f"
			if name == "no element" {
				fn = "g"
			}
			_, err := translate(t, src, fn)
			var u *verify.Unsupported
			if !errors.As(err, &u) || !strings.Contains(u.Reason, "recursion") {
				t.Errorf("want recursion refused, got %v", err)
			}
		})
	}
}

// What is still out of scope says why.
func TestAListOfTuplesIsRefused(t *testing.T) {
	_, err := translate(t, "meow f(xs litter[(int, int)]) int\n  vow prey >= 0\n{\n  0\n}\n", "f")
	var u *verify.Unsupported
	if !errors.As(err, &u) || !strings.Contains(u.Reason, "a list of tuples") {
		t.Errorf("got %v", err)
	}
}
