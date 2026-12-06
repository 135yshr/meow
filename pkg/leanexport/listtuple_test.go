package leanexport_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

// exportOne exports src and fails unless every function in it was exported.
func exportOne(t *testing.T, src string, opts leanexport.Options) string {
	t.Helper()
	r := export(t, src, opts)
	if len(r.Skipped) > 0 {
		t.Fatalf("skipped %v\n%s", r.Skipped, r.Source)
	}
	return r.Source
}

// wantDef checks that the file holds def, line for line.
func wantDef(t *testing.T, src, def string) {
	t.Helper()
	if !strings.Contains(src, def) {
		t.Errorf("want:\n%s\ngot:\n%s", def, src)
	}
}

// reasonFor answers why fn was left out, or "" when it was not.
func reasonFor(r *leanexport.Result, fn string) string {
	for _, s := range r.Skipped {
		if s.Func == fn {
			return s.Reason
		}
	}
	return ""
}

// A list is a Lean List, and a list pattern a Lean list pattern; a peek on a
// parameter matches the parameter itself, so the recursion on the rest is
// structural and Lean sees that it ends.
func TestAListPatternIsALeanListPattern(t *testing.T) {
	src := exportOne(t, `meow sum(xs litter[int]) int {
  peek(xs) {
    [] => 0,
    [x, ..rest] => x + sum(rest)
  }
}
`, leanexport.Options{})
	wantDef(t, src, "def sum (xs : List Int64) : Int64 :=\n  match xs with\n  | [] => 0\n  | x :: rest => x + sum rest\n")
}

// A pattern of an exact length is a list literal pattern, one whose rest is
// thrown away ends in _, and patterns nest.
func TestListPatternsOfEachShape(t *testing.T) {
	src := exportOne(t, `meow shape(xs litter[litter[int]]) int {
  peek(xs) {
    [] => 0,
    [[]] => 1,
    [[a, b]] => a + b,
    [[a, ..more], .._] => a,
    [_, ..others] => 9
  }
}
`, leanexport.Options{})
	wantDef(t, src, "def shape (xs : List (List Int64)) : Int64 :=\n  match xs with\n  | [] => 0\n  | [[]] => 1\n  | [[a, b]] => a + b\n  | (a :: more) :: _ => a\n  | _ :: others => 9\n")
}

// A literal in a list pattern is a Lean literal pattern.
func TestALiteralInAListPattern(t *testing.T) {
	src := exportOne(t, `meow first_is_zero(xs litter[int]) bool {
  peek(xs) {
    [0, .._] => yarn,
    _ => hairball
  }
}
`, leanexport.Options{})
	wantDef(t, src, "  match xs with\n  | 0 :: _ => true\n  | _ => false\n")
}

// A tuple is a Lean product: its type, its value and its pattern.
func TestATupleIsALeanProduct(t *testing.T) {
	src := exportOne(t, `meow swap(p (int, bool)) (bool, int) {
  peek(p) {
    (a, b) => (b, a)
  }
}
`, leanexport.Options{})
	wantDef(t, src, "def swap (p : Int64 × Bool) : Bool × Int64 :=\n  match p with\n  | (a, b) => (b, a)\n")
}

// A tuple inside a tuple is parenthesised in its type, where × groups to the
// right.
func TestANestedTupleType(t *testing.T) {
	src := exportOne(t, `meow inner(p ((int, int), bool)) int {
  peek(p) {
    ((a, b), c) => a + b
  }
}
`, leanexport.Options{})
	wantDef(t, src, "def inner (p : (Int64 × Int64) × Bool) : Int64 :=\n  match p with\n  | ((a, b), c) => a + b\n")
}

// A binding that takes a tuple apart is a Lean pattern let.
func TestATupleBindingIsAPatternLet(t *testing.T) {
	for name, src := range map[string]string{
		"meow":    "meow pair(p (int, int)) int {\n  nyan (a, _) = p\n  nyan (_, b) = p\n  a + b\n}\n",
		"whisker": "fn pair(p (Int, Int)) Int {\n  (a, _) := p\n  (_, b) := p\n  a + b\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			out := exportOne(t, src, leanexport.Options{})
			wantDef(t, out, "def pair (p : Int64 × Int64) : Int64 :=\n  let (a, _) := p\n  let (_, b) := p\n  a + b\n")
		})
	}
}

// A list literal is given its type, which Lean would otherwise take for a list
// of Nat. The checker leaves the elements of an empty list unknown, and Lean
// takes them from the function's result.
func TestAListLiteralHasItsType(t *testing.T) {
	src := exportOne(t, `meow none() litter[int] {
  []
}
meow two() litter[int] {
  [1, 2]
}
`, leanexport.Options{})
	wantDef(t, src, "def none : List Int64 := []\n")
	wantDef(t, src, "def two : List Int64 := ([1, 2] : List Int64)\n")
}

// A guard is not a Lean pattern: the arm tests it, and when it fails the arms
// after it are tried in a match of their own. An arm that the guarded one
// covers is left out of the outer match, where Lean would call it redundant,
// and tried there.
func TestAGuardFallsThroughToTheArmsAfterIt(t *testing.T) {
	for name, src := range map[string]string{
		"meow":    "meow lead(xs litter[int]) int {\n  peek(xs) {\n    [x, .._] sniff (x > 0) => x,\n    [x, .._] => 0 - x,\n    [] => 0\n  }\n}\n",
		"whisker": "fn lead(xs List[Int]) Int {\n  match xs {\n    [x, .._] if x > 0 => x,\n    [x, .._] => 0 - x,\n    [] => 0\n  }\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			out := exportOne(t, src, leanexport.Options{})
			wantDef(t, out, "def lead (xs : List Int64) : Int64 :=\n"+
				"  match xs with\n"+
				"  | x :: _ => if x > 0 then x else (match xs with\n"+
				"    | x :: _ => 0 - x\n"+
				"    | [] => 0)\n"+
				"  | [] => 0\n")
		})
	}
}

// The arms before a guarded one that cannot match are tried again after it, so
// that Lean sees the inner match cover every value.
func TestAGuardsFallbackKeepsTheEarlierArms(t *testing.T) {
	src := exportOne(t, `meow f(xs litter[int]) int {
  peek(xs) {
    [] => 0,
    [x, .._] sniff (x > 0) => x,
    [_, .._] => 1
  }
}
`, leanexport.Options{})
	wantDef(t, src, "  match xs with\n"+
		"  | [] => 0\n"+
		"  | x :: _ => if x > 0 then x else (match xs with\n"+
		"    | [] => 0\n"+
		"    | _ :: _ => 1)\n")
}

// A guarded arm whose pattern binds the name of the subject would hide it from
// the arms tried after it, so the subject is bound to a name of its own.
func TestAGuardThatHidesTheSubject(t *testing.T) {
	src := exportOne(t, `meow f(xs litter[litter[int]]) int {
  peek(xs) {
    [xs, .._] sniff (xs == []) => 0,
    _ => 1
  }
}
`, leanexport.Options{})
	wantDef(t, src, "  let __s := xs\n  match __s with\n  | xs :: _ => if xs == [] then 0 else (match __s with\n    | _ => 1)\n  | _ => 1\n")
}

// A subject that is not a name is bound to one, as it is for a peek over
// numbers.
func TestASubjectThatIsNotANameIsBound(t *testing.T) {
	src := exportOne(t, `meow f(a int, b int) int {
  peek((a, b)) {
    (0, y) => y,
    (x, _) => x
  }
}
`, leanexport.Options{})
	wantDef(t, src, "  let __s := (a, b)\n  match __s with\n  | (0, y) => y\n  | (x, _) => x\n")
}

// An arm that an earlier one already covers can never be taken; Lean refuses
// it as redundant, so it is left out.
func TestAnArmThatCannotBeReachedIsLeftOut(t *testing.T) {
	src := exportOne(t, `meow f(xs litter[int]) int {
  peek(xs) {
    _ => 0,
    [] => 1
  }
}
`, leanexport.Options{})
	wantDef(t, src, "  match xs with\n  | _ => 0\n")
	if strings.Contains(src, "| [] => 1") {
		t.Errorf("the unreachable arm was written:\n%s", src)
	}
}

// A range is not a Lean pattern, and inside a list or a tuple it cannot be
// tested as a guard is, so the function is left out with the reason. (A peek
// that does not cover every value without its guards never gets here: the
// checker refuses it.)
func TestARangeInsideAListPatternIsLeftOut(t *testing.T) {
	r := export(t, `meow ranged(xs litter[int]) int {
  peek(xs) {
    [1..9, .._] => 1,
    _ => 0
  }
}
meow fine(xs litter[int]) int {
  peek(xs) {
    [] => 0,
    _ => 1
  }
}
`, leanexport.Options{})
	if got := reasonFor(r, "ranged"); !strings.Contains(got, "a range inside a list or tuple pattern") {
		t.Errorf("reason %q", got)
	}
	if len(r.Exported) != 1 || r.Exported[0] != "fine" {
		t.Errorf("exported %v", r.Exported)
	}
}

// A list whose elements Lean cannot say is still refused, and says it is a
// list.
func TestAListOfWhatLeanCannotSay(t *testing.T) {
	r := export(t, "meow f(xs litter[basket[int]]) int {\n  0\n}\n", leanexport.Options{})
	if got := reasonFor(r, "f"); !strings.Contains(got, "list") || !strings.Contains(got, "basket") {
		t.Errorf("reason %q", got)
	}
}

// A contract over a list or a tuple is a theorem like any other.
func TestATheoremOverAListAndATuple(t *testing.T) {
	src := exportOne(t, `meow count(xs litter[int]) int
  vow prey >= 0
{
  peek(xs) {
    [] => 0,
    [_, ..rest] => 1 + count(rest)
  }
}
meow fst(p (int, int)) int
  vow prey == fst(p)
{
  nyan (a, _) = p
  a
}
`, leanexport.Options{Theorems: true})
	wantDef(t, src, "theorem count_ensures_1 (xs : List Int64) : count xs >= 0 := by sorry\n")
	wantDef(t, src, "theorem fst_ensures_1 (p : Int64 × Int64) : fst p == fst p := by sorry\n")
}
