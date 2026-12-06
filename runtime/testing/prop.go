package meowtest

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/135yshr/meow/runtime/meowrt"
)

// The environment variables `meow test -seed` and `-prop-count` hand to the
// test binary.
const (
	EnvPropSeed  = "MEOW_PROP_SEED"
	EnvPropCount = "MEOW_PROP_COUNT"
)

// DefaultPropCount is how many generated inputs a prop_ function is run on
// when -prop-count is not given.
const DefaultPropCount = 100

// PropConfig reads the seed and the case count from the environment. With no
// seed given, one is drawn from the clock, so that a failure can still be
// reproduced from the seed it reports.
func PropConfig() (seed uint64, count int, err error) {
	count = DefaultPropCount
	if s := os.Getenv(EnvPropCount); s != "" {
		n, perr := strconv.Atoi(s)
		if perr != nil || n < 1 {
			return 0, 0, fmt.Errorf(meowrt.Say("Hiss! the number of cases must be 1 or more, got %q, nya~"), s)
		}
		count = n
	}
	if s := os.Getenv(EnvPropSeed); s != "" {
		n, perr := strconv.ParseUint(s, 10, 64)
		if perr != nil {
			return 0, 0, fmt.Errorf(meowrt.Say("Hiss! the seed must be a non-negative whole number, got %q, nya~"), s)
		}
		return n, count, nil
	}
	return uint64(time.Now().UnixNano()), count, nil
}

// Prop runs a prop_ function: first on the examples its body listed with
// seed(...), which are not counted, then on count generated inputs. A failing
// input is shrunk, and the report names the smallest one, the one first found,
// and the seed.
//
// names and typeNames describe the parameters, one each; fn takes them boxed.
func Prop(name string, names, typeNames []string, examples [][]meowrt.Value, fn func(args ...meowrt.Value) meowrt.Value) meowrt.Value {
	seed, count, err := PropConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		exitFn(2)
		return meowrt.NewUnit()
	}
	return runProp(name, names, typeNames, examples, fn, seed, count, "")
}

// ContractProp tries the contract of a function the test file did not write a
// property for. It runs the function on generated inputs; an input that does
// not satisfy a requires clause is thrown away and not counted, and a result
// that breaks an ensures clause, or any other failure, falsifies the contract.
// When nearly every input is thrown away the contract was not really tried, and
// the function is skipped rather than passed or failed.
//
// fnName is the function's own name; the check reports as "contract of fnName".
func ContractProp(fnName string, names, typeNames []string, fn func(args ...meowrt.Value) meowrt.Value) meowrt.Value {
	seed, count, err := PropConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		exitFn(2)
		return meowrt.NewUnit()
	}
	return runProp("contract of "+fnName, names, typeNames, nil, fn, seed, count, fnName)
}

// A contract run is skipped when discardNum/discardDen of the inputs tried did
// not satisfy a requires clause; it tries at most attemptsPerCase inputs for
// each case it wants.
const (
	discardNum, discardDen = 9, 10
	attemptsPerCase        = 10
)

// isPrecondition reports whether a failure is the named function refusing its
// input at a requires clause (a beg), as opposed to anything breaking inside it.
// A contract is a defect, and a defect is not an error to look for in a
// message: the function's refusal is recognized by what it is, a violation of
// that function's own precondition.
func isPrecondition(fnName string, f *Failure) bool {
	return f != nil && f.Violation != nil && f.Violation.Kind == meowrt.KindBeg && f.Violation.Function == fnName
}

func runProp(name string, names, typeNames []string, examples [][]meowrt.Value, fn func(args ...meowrt.Value) meowrt.Value, seed uint64, count int, contractOf string) meowrt.Value {
	gens := make([]Gen, len(typeNames))
	for i, tn := range typeNames {
		g, ok := GenFor(tn)
		if !ok {
			return recordProp(name, false, fmt.Sprintf(meowrt.Say("Hiss! cannot generate a value of type %s, nya~"), tn))
		}
		gens[i] = g
	}
	prop := func(args []meowrt.Value) *Failure {
		f := callProp(fn, args)
		if contractOf != "" && isPrecondition(contractOf, f) {
			// An input the function refuses is no counter-example. Treated as a
			// pass, shrinking will not be led onto one either.
			return nil
		}
		return f
	}

	fail := func(args []meowrt.Value, f *Failure, cases int, example bool) meowrt.Value {
		small, sf, _ := Shrink(prop, gens, args, f)
		var b strings.Builder
		if example {
			fmt.Fprintf(&b, "falsified by an example")
		} else {
			fmt.Fprintf(&b, "falsified after %d cases", cases)
		}
		fmt.Fprintf(&b, "\n    %s", formatArgs(names, small))
		if sf != nil && sf.Msg != "" {
			fmt.Fprintf(&b, "\n    %s", indentLines(sf.said(), "    "))
		}
		if formatArgs(names, small) != formatArgs(names, args) {
			fmt.Fprintf(&b, "\n    original: %s", formatArgs(names, args))
		}
		fmt.Fprintf(&b, "\n    seed: %d", seed)
		return recordProp(name, false, b.String())
	}

	for _, ex := range examples {
		if f := prop(ex); f != nil {
			return fail(ex, f, 0, true)
		}
	}
	r := NewRand(seed)
	if contractOf != "" {
		return runContract(name, contractOf, gens, fn, r, count, fail)
	}
	for i := range count {
		args := make([]meowrt.Value, len(gens))
		for j, g := range gens {
			// Each argument starts at its own edge, so the edge phase pairs
			// different edge values rather than the same one with itself.
			args[j] = g.Generate(r, i+j)
		}
		if f := prop(args); f != nil {
			return fail(args, f, i+1, false)
		}
	}
	return recordProp(name, true, fmt.Sprintf("(%d cases)", count))
}

// runContract draws inputs until count of them satisfy the function's
// requires clauses. An input that does not is dropped without being counted.
func runContract(name, fnName string, gens []Gen, fn func(args ...meowrt.Value) meowrt.Value, r *rand.Rand, count int,
	fail func([]meowrt.Value, *Failure, int, bool) meowrt.Value) meowrt.Value {
	valid, attempts := 0, 0
	for valid < count && attempts < count*attemptsPerCase {
		args := make([]meowrt.Value, len(gens))
		for j, g := range gens {
			args[j] = g.Generate(r, attempts+j)
		}
		attempts++
		f := callProp(fn, args)
		if isPrecondition(fnName, f) {
			continue
		}
		valid++
		if f != nil {
			return fail(args, f, valid, false)
		}
	}
	if valid < count && (attempts-valid)*discardDen >= attempts*discardNum {
		return recordSkip(name, fmt.Sprintf("too few valid inputs: only %d of %d generated satisfied requires, so the contract was not tried, nya~", valid, attempts))
	}
	return recordProp(name, true, fmt.Sprintf("(%d cases)", valid))
}

// panicMessage is what a panic says, in meow's own words: a Furball's message
// as it was raised, not as the program's dialect prints it, since a failure is
// told apart by its words (isPrecondition) and voiced only when it is printed.
func panicMessage(r any) string {
	if f, ok := r.(*meowrt.Furball); ok {
		return f.Msg()
	}
	return fmt.Sprint(r)
}

// indentLines puts indent at the start of every line of s but the first, which
// the caller has already placed: a report that spans lines, a broken contract's
// values, stays under the line it belongs to.
func indentLines(s, indent string) string {
	return strings.ReplaceAll(s, "\n", "\n"+indent)
}

// callProp runs the property once. A Furball it returns, unless it handled
// it, and a panic are both failures — told apart, so that shrinking does not
// wander from one into the other.
func callProp(fn func(args ...meowrt.Value) meowrt.Value, args []meowrt.Value) (fail *Failure) {
	defer func() {
		if r := recover(); r != nil {
			if v, ok := meowrt.AsViolation(r); ok {
				fail = &Failure{Kind: FailViolation, Msg: v.Report(), Said: v.Report(), Violation: v}
				return
			}
			if af, ok := r.(meowrt.AssertionFailure); ok {
				f := &meowrt.Furball{Message: af.Message}
				fail = &Failure{Kind: FailAssert, Msg: f.Msg(), Said: f.String()}
				return
			}
			fail = &Failure{Kind: FailPanic, Msg: "panic: " + panicMessage(r), Said: "panic: " + meowrt.SayPanic(r)}
		}
	}()
	if f, ok := meowrt.AsFurball(fn(args...)); ok {
		return &Failure{Kind: FailAssert, Msg: f.Msg(), Said: f.String()}
	}
	return nil
}

func formatArgs(names []string, args []meowrt.Value) string {
	parts := make([]string, len(args))
	for i, a := range args {
		name := fmt.Sprintf("arg%d", i+1)
		if i < len(names) {
			name = names[i]
		}
		parts[i] = name + " = " + formatValue(a)
	}
	return strings.Join(parts, ", ")
}

func formatValue(v meowrt.Value) string {
	if s, ok := v.(*meowrt.String); ok {
		return strconv.Quote(s.Val)
	}
	return v.String()
}

// recordSkip prints the line for a check that could not be run, and records it
// as neither passed nor failed.
func recordSkip(name, detail string) meowrt.Value {
	fmt.Fprintf(output, "  SKIP: %s - %s\n", name, meowrt.Say(detail))
	results = append(results, testResult{name: name, skipped: true, msg: detail})
	return meowrt.NewUnit()
}

// recordProp prints the line for a prop_ function and records its result for
// the summary, the way Run does for a test_ function. detail is already in the
// program's voice: it quotes the inputs that failed, which are printed as they
// were generated.
func recordProp(name string, passed bool, detail string) meowrt.Value {
	status := "PASS"
	if !passed {
		status = "FAIL"
	}
	if passed {
		fmt.Fprintf(output, "  %s: %s %s\n", status, name, detail)
		results = append(results, testResult{name: name, passed: true})
	} else {
		fmt.Fprintf(output, "  %s: %s - %s\n", status, name, detail)
		results = append(results, testResult{name: name, passed: false, msg: detail})
	}
	return meowrt.NewBool(passed)
}
