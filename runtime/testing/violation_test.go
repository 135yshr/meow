package meowtest_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
	meowtest "github.com/135yshr/meow/runtime/testing"
)

// breaks is a function that breaks fn's beg, as a generated contract check does.
func breaks(fn, clause string, kv ...any) *meowrt.Func {
	return meowrt.NewFunc(fn, func(...meowrt.Value) meowrt.Value {
		meowrt.Violated(meowrt.KindBeg, fn, clause, "t.nyan:1:1", kv...)
		return meowrt.NewNil()
	})
}

func TestBetrayPassesWhenAContractBreaksAndReturnsTheReport(t *testing.T) {
	setup(t)
	v := meowtest.Betray(breaks("clamp", "lo <= hi", "lo", meowrt.NewInt(5), "hi", meowrt.NewInt(2)))
	k, ok := v.(*meowrt.Kitty)
	if !ok {
		t.Fatalf("got %T (%v), want the report", v, v)
	}
	if got := k.Fields["clause"].(*meowrt.String).Val; got != "lo <= hi" {
		t.Errorf("clause = %q", got)
	}
}

func TestBetrayFailsWhenTheFunctionRunsToTheEnd(t *testing.T) {
	setup(t)
	v := failing(func() meowrt.Value {
		return meowtest.Betray(meowrt.NewFunc("ok", func(...meowrt.Value) meowrt.Value { return meowrt.NewInt(1) }))
	})
	f, ok := v.(*meowrt.Furball)
	if !ok || !strings.Contains(f.Msg(), "ran to the end") {
		t.Errorf("got %v", v)
	}
}

func TestBetrayFailsOnAnOrdinaryError(t *testing.T) {
	setup(t)
	for name, fn := range map[string]*meowrt.Func{
		"a returned furball": meowrt.NewFunc("e", func(...meowrt.Value) meowrt.Value { return meowrt.NewFurball("Hiss! boom, nya~") }),
		"a raised error":     meowrt.NewFunc("e", func(...meowrt.Value) meowrt.Value { panic(meowrt.Raise(meowrt.NewString("boom"))) }),
	} {
		v := failing(func() meowrt.Value { return meowtest.Betray(fn) })
		f, ok := v.(*meowrt.Furball)
		if !ok || !strings.Contains(f.Msg(), "failed with an error") {
			t.Errorf("%s: got %v", name, v)
		}
	}
}

// A test that ends at a broken contract fails, with the report; the next test
// runs.
func TestRunReportsAViolationAsAFailureAndGoesOn(t *testing.T) {
	out, code := setup(t)
	meowtest.Run(meowrt.NewString("test_a"), breaks("clamp", "lo <= hi", "lo", meowrt.NewInt(5)))
	meowtest.Run(meowrt.NewString("test_b"), meowrt.NewFunc("b", func(...meowrt.Value) meowrt.Value { return meowrt.NewNil() }))
	meowtest.Report()

	got := out.String()
	for _, want := range []string{
		"FAIL: test_a - t.nyan:1:1: Yowl! clamp's beg was ignored: lo <= hi, nya~\n      lo = 5\n",
		"PASS: test_b",
		"1 passed, 1 failed",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if *code != 1 {
		t.Errorf("exit status %d, want 1 (tests failed)", *code)
	}
}

// The properties of a contract rely on seeing a violation: a requires the
// generated input does not meet is dropped without being counted, and an
// ensures that breaks falsifies the contract.
func TestContractPropDropsInputsThatBreakItsOwnRequires(t *testing.T) {
	out, _ := setup(t)
	t.Setenv(meowtest.EnvPropSeed, "7")
	meowtest.ContractProp("f", []string{"x"}, []string{"int"}, func(args ...meowrt.Value) meowrt.Value {
		n, _ := meowrt.TryAsInt(args[0])
		if n <= 0 {
			meowrt.Violated(meowrt.KindBeg, "f", "x > 0", "", "x", args[0])
		}
		return args[0]
	})
	if got := out.String(); !strings.Contains(got, "PASS: contract of f (100 cases)") {
		t.Errorf("got:\n%s", got)
	}
}

func TestContractPropFalsifiedByABrokenEnsures(t *testing.T) {
	out, _ := setup(t)
	t.Setenv(meowtest.EnvPropSeed, "7")
	meowtest.ContractProp("g", []string{"x"}, []string{"int"}, func(args ...meowrt.Value) meowrt.Value {
		n, _ := meowrt.TryAsInt(args[0])
		if n >= 10 {
			meowrt.Violated(meowrt.KindVow, "g", "prey < 10", "t.nyan:1:1", "prey", args[0])
		}
		return args[0]
	})
	got := out.String()
	for _, want := range []string{"FAIL: contract of g - falsified", "x = 10", "Yowl! g broke its vow: prey < 10"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

// Another function's broken beg inside the one being tried is a real defect, not
// the function refusing its input.
func TestContractPropDoesNotDropAnotherFunctionsBeg(t *testing.T) {
	out, _ := setup(t)
	t.Setenv(meowtest.EnvPropSeed, "7")
	meowtest.ContractProp("f", []string{"x"}, []string{"int"}, func(args ...meowrt.Value) meowrt.Value {
		meowrt.Violated(meowrt.KindBeg, "helper", "x > 0", "t.nyan:2:2", "x", args[0])
		return args[0]
	})
	if got := out.String(); !strings.Contains(got, "FAIL: contract of f") {
		t.Errorf("got:\n%s", got)
	}
}

// The failure says its framing once: the error it quotes is given without its
// own opener and closer, in each dialect's voice.
func TestBetrayFailureReadsCleanlyOnceInEachVoice(t *testing.T) {
	setup(t)
	fails := func(msg meowrt.Value) *meowrt.Func {
		return meowrt.NewFunc("e", func(...meowrt.Value) meowrt.Value { return msg })
	}
	for name, tt := range map[string]struct {
		fn   *meowrt.Func
		want string
	}{
		"a runtime error": {fails(meowrt.NewFurball("Hiss! Division by zero, nya~")),
			"Hiss! betray expected the function to break a contract, but it failed with an error: Division by zero, nya~"},
		"a raised error": {meowrt.NewFunc("e", func(...meowrt.Value) meowrt.Value { panic(meowrt.Raise(meowrt.NewString("boom"))) }),
			"Hiss! betray expected the function to break a contract, but it failed with an error: boom, nya~"},
	} {
		f, ok := failing(func() meowrt.Value { return meowtest.Betray(tt.fn) }).(*meowrt.Furball)
		if !ok {
			t.Fatalf("%s: not a failure", name)
		}
		if got := f.String(); got != tt.want {
			t.Errorf("%s: meow says %q, want %q", name, got, tt.want)
		}
	}

	meowrt.UseWords(map[string]string{"Hiss!": "error:", "nya~": "", "betray": "assert_violates"})
	t.Cleanup(func() { meowrt.UseWords(nil) })
	f, _ := failing(func() meowrt.Value { return meowtest.Betray(fails(meowrt.NewFurball("Hiss! Division by zero, nya~"))) }).(*meowrt.Furball)
	if want := "error: assert_violates expected the function to break a contract, but it failed with an error: Division by zero"; f.String() != want {
		t.Errorf("whisker says %q, want %q", f.String(), want)
	}
}
