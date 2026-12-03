package meowtest

import (
	"fmt"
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
			return 0, 0, fmt.Errorf("Hiss! the number of cases must be 1 or more, got %q, nya~", s)
		}
		count = n
	}
	if s := os.Getenv(EnvPropSeed); s != "" {
		n, perr := strconv.ParseUint(s, 10, 64)
		if perr != nil {
			return 0, 0, fmt.Errorf("Hiss! the seed must be a non-negative whole number, got %q, nya~", s)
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
		fmt.Fprintln(os.Stderr, err)
		exitFn(2)
		return meowrt.NewNil()
	}
	return runProp(name, names, typeNames, examples, fn, seed, count)
}

func runProp(name string, names, typeNames []string, examples [][]meowrt.Value, fn func(args ...meowrt.Value) meowrt.Value, seed uint64, count int) meowrt.Value {
	gens := make([]Gen, len(typeNames))
	for i, tn := range typeNames {
		g, ok := GenFor(tn)
		if !ok {
			return recordProp(name, false, fmt.Sprintf("Hiss! cannot generate a value of type %s, nya~", tn))
		}
		gens[i] = g
	}
	prop := func(args []meowrt.Value) *Failure { return callProp(fn, args) }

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
			fmt.Fprintf(&b, "\n    %s", sf.Msg)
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
	for i := 0; i < count; i++ {
		args := make([]meowrt.Value, len(gens))
		for j, g := range gens {
			args[j] = g.Generate(r, i)
		}
		if f := prop(args); f != nil {
			return fail(args, f, i+1, false)
		}
	}
	return recordProp(name, true, fmt.Sprintf("(%d cases)", count))
}

// callProp runs the property once. A Furball it returns, unless it handled
// it, and a panic are both failures — told apart, so that shrinking does not
// wander from one into the other.
func callProp(fn func(args ...meowrt.Value) meowrt.Value, args []meowrt.Value) (fail *Failure) {
	defer func() {
		if r := recover(); r != nil {
			fail = &Failure{Kind: FailPanic, Msg: fmt.Sprintf("panic: %v", r)}
		}
	}()
	if f, ok := meowrt.AsFurball(fn(args...)); ok {
		return &Failure{Kind: FailAssert, Msg: f.Message}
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

// recordProp prints the line for a prop_ function and records its result for
// the summary, the way Run does for a test_ function.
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
