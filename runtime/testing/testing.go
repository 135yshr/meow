package meowtest

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/135yshr/meow/runtime/meowrt"
)

// testFailure was previously used as a panic sentinel for assertion failures.
// After the panic-to-Furball migration, assertions return *meowrt.Furball
// values that propagate via the codegen's short-circuit. The type is kept
// for any remaining recover() compatibility but is no longer raised.
type testFailure struct {
	message string
}

// assertionFailure constructs a Furball that represents a test assertion
// failure. Generated code's statement-level short-circuit returns it from
// the enclosing test function, where Run inspects it.
func assertionFailure(msg string) meowrt.Value {
	return &meowrt.Furball{Message: msg}
}

// panicSaid is a panic that ended a test, in the program's voice. A broken
// contract is a defect and fails the test as one — with its report, whose values
// sit on lines of their own under the test's — and the run goes on to the next
// test, as it does for any other failure.
func panicSaid(r any) string {
	if v, ok := meowrt.AsViolation(r); ok {
		return strings.ReplaceAll(v.Report(), "\n", "\n    ")
	}
	return meowrt.SayPanic(r)
}

type testResult struct {
	name    string
	passed  bool
	skipped bool // could not be run: neither passed nor failed
	msg     string
}

var (
	output  io.Writer = os.Stdout
	results []testResult
	exitFn  = func(code int) { os.Exit(code) }
)

// Reset clears accumulated test results and reconfigures output/exit.
func Reset(w io.Writer, exit func(int)) {
	results = nil
	if w != nil {
		output = w
	} else {
		output = os.Stdout
	}
	if exit != nil {
		exitFn = exit
	} else {
		exitFn = func(code int) { os.Exit(code) }
	}
}

// Judge asserts that a condition is truthy. On failure it returns a Furball
// whose propagation through the enclosing test function signals the failure
// to Run/Catwalk. Returns NewNil on success.
func Judge(args ...meowrt.Value) meowrt.Value {
	if len(args) < 1 {
		return &meowrt.Furball{Message: "Hiss! " + meowrt.Word("judge") + " expects at least 1 argument, nya~"}
	}
	if f, ok := args[0].(*meowrt.Furball); ok && !f.Handled {
		return f
	}
	if !args[0].IsTruthy() {
		msg := "assertion failed: expected truthy value"
		if len(args) >= 2 {
			msg = args[1].String()
		}
		return assertionFailure(msg)
	}
	return meowrt.NewNil()
}

// Expect asserts that two values are equal (by String representation).
func Expect(args ...meowrt.Value) meowrt.Value {
	if len(args) < 2 {
		return &meowrt.Furball{Message: "Hiss! " + meowrt.Word("expect") + " expects at least 2 arguments, nya~"}
	}
	if f, ok := args[0].(*meowrt.Furball); ok && !f.Handled {
		return f
	}
	if f, ok := args[1].(*meowrt.Furball); ok && !f.Handled {
		return f
	}
	actual := args[0]
	expected := args[1]
	if actual.String() != expected.String() {
		msg := fmt.Sprintf("expected %s, got %s", expected.String(), actual.String())
		if len(args) >= 3 {
			msg = fmt.Sprintf("%s: expected %s, got %s", args[2].String(), expected.String(), actual.String())
		}
		return assertionFailure(msg)
	}
	return meowrt.NewNil()
}

// Betray asserts that calling fn breaks a contract, and answers with the report
// of the break: a value whose kind, function, clause, values and position can be
// read. Whisker spells it assert_violates.
//
// It is the one place a defect is looked at rather than ended on. A contract
// violation is not an error, so nothing in a program can catch one, and a test
// of a contract needs to see it happen; this sees it, once, and hands it back.
//
// Like the other assertions it fails by returning a Furball, which ends the test
// that called it: when fn returns, so the contract held; and when fn fails with
// an error, since an error is not what was being asked for.
func Betray(fn meowrt.Value) (result meowrt.Value) {
	name := meowrt.Word("betray")
	f, ok := fn.(*meowrt.Func)
	if !ok {
		if fb, ok := fn.(*meowrt.Furball); ok && !fb.Handled {
			return fb
		}
		return assertionFailure(fmt.Sprintf("Hiss! %s expects a function, got %s, nya~", name, fn.Type()))
	}
	// A violation is raised from inside the function that broke its contract,
	// which leaves the program pointing there. Taken here, it goes back to
	// where betray was called, so what fails next is reported where it happens.
	here := meowrt.Where()
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if v, ok := meowrt.AsViolation(r); ok {
			meowrt.Here(here)
			result = v.Value()
			return
		}
		switch e := r.(type) {
		case meowrt.Raised:
			result = notAViolation(name, e.Msg())
		case string:
			result = notAViolation(name, e)
		default:
			panic(r)
		}
	}()
	ret := f.Call()
	if fb, ok := meowrt.AsFurball(ret); ok {
		return notAViolation(name, fb.Msg())
	}
	return assertionFailure(fmt.Sprintf("Hiss! %s expected the function to break a contract, but it ran to the end, nya~", name))
}

// notAViolation is Betray's failure for a function that failed with an error,
// which is a different thing from breaking a contract and is said to be.
func notAViolation(name, msg string) meowrt.Value {
	return assertionFailure(fmt.Sprintf("Hiss! %s expected the function to break a contract, but it failed with an error: %s, nya~", name, bare(msg)))
}

// bare is an error's message without the opener and the closer it was said
// with, so that it can sit inside a message that has its own: the framing is
// said once, in the program's voice, and what the error reported is left to
// read as the sentence's own end. What the error says is kept as it is.
func bare(msg string) string {
	msg = strings.TrimPrefix(msg, "Hiss! ")
	for _, closer := range []string{", nya~", " nya~"} {
		if trimmed, ok := strings.CutSuffix(msg, closer); ok {
			return trimmed
		}
	}
	return msg
}

// Refuse asserts that a condition is falsy.
func Refuse(args ...meowrt.Value) meowrt.Value {
	if len(args) < 1 {
		return &meowrt.Furball{Message: "Hiss! " + meowrt.Word("refuse") + " expects at least 1 argument, nya~"}
	}
	if f, ok := args[0].(*meowrt.Furball); ok && !f.Handled {
		return f
	}
	if args[0].IsTruthy() {
		msg := "assertion failed: expected falsy value"
		if len(args) >= 2 {
			msg = args[1].String()
		}
		return assertionFailure(msg)
	}
	return meowrt.NewNil()
}

// Run executes a named test function, recording the result.
// A returned *Furball (from a failed assertion that propagated via short-circuit)
// or any panic is treated as a failure.
func Run(args ...meowrt.Value) meowrt.Value {
	if len(args) < 2 {
		return &meowrt.Furball{Message: "Hiss! run expects 2 arguments (name, fn), nya~"}
	}
	name, ok := args[0].(*meowrt.String)
	if !ok {
		return &meowrt.Furball{Message: fmt.Sprintf("Hiss! run expects a String name, got %s, nya~", args[0].Type())}
	}
	fn, ok := args[1].(*meowrt.Func)
	if !ok {
		return &meowrt.Furball{Message: fmt.Sprintf("Hiss! run expects a Func, got %s, nya~", args[1].Type())}
	}

	passed := true
	var msg string
	func() {
		defer func() {
			if r := recover(); r != nil {
				passed = false
				if tf, ok := r.(testFailure); ok {
					msg = meowrt.Say(tf.message)
				} else {
					msg = panicSaid(r)
				}
			}
		}()
		ret := fn.Call()
		if f, ok := ret.(*meowrt.Furball); ok {
			passed = false
			msg = f.String()
		}
	}()

	status := "PASS"
	if !passed {
		status = "FAIL"
	}
	fmt.Fprintf(output, "  %s: %s", status, name.Val)
	if msg != "" {
		fmt.Fprintf(output, " - %s", msg)
	}
	fmt.Fprintln(output)

	results = append(results, testResult{name: name.Val, passed: passed, msg: msg})
	return meowrt.NewBool(passed)
}

// Catwalk executes a named function, captures stdout, and compares it with
// the expected output. A Furball return (from a failed assertion) or a panic
// inside the function counts as a failure.
func Catwalk(args ...meowrt.Value) meowrt.Value {
	if len(args) < 3 {
		return &meowrt.Furball{Message: "Hiss! catwalk expects 3 arguments (name, fn, expected), nya~"}
	}
	name, ok := args[0].(*meowrt.String)
	if !ok {
		return &meowrt.Furball{Message: fmt.Sprintf("Hiss! catwalk expects a String name, got %s, nya~", args[0].Type())}
	}
	fn, ok := args[1].(*meowrt.Func)
	if !ok {
		return &meowrt.Furball{Message: fmt.Sprintf("Hiss! catwalk expects a Func, got %s, nya~", args[1].Type())}
	}
	expected, ok := args[2].(*meowrt.String)
	if !ok {
		return &meowrt.Furball{Message: fmt.Sprintf("Hiss! catwalk expects a String expected, got %s, nya~", args[2].Type())}
	}

	// Capture stdout using os.Pipe.
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return &meowrt.Furball{Message: fmt.Sprintf("Hiss! cannot create pipe, nya~: %v", err)}
	}
	os.Stdout = w

	// Read pipe output in a goroutine to prevent deadlock.
	captured := make(chan string)
	go func() {
		var buf bytes.Buffer
		buf.ReadFrom(r)
		captured <- buf.String()
	}()

	passed := true
	var msg string
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				passed = false
				if tf, ok := rec.(testFailure); ok {
					msg = meowrt.Say(tf.message)
				} else if _, ok := meowrt.AsViolation(rec); ok {
					msg = panicSaid(rec)
				} else {
					msg = "panic: " + meowrt.SayPanic(rec)
				}
			}
		}()
		ret := fn.Call()
		if f, ok := ret.(*meowrt.Furball); ok {
			passed = false
			msg = f.String()
		}
	}()

	// Close writer and restore stdout.
	w.Close()
	os.Stdout = oldStdout
	got := <-captured
	r.Close()

	// Compare output if function didn't panic.
	if passed && got != expected.Val {
		passed = false
		msg = fmt.Sprintf("output mismatch:\ngot:\n%swant:\n%s", got, expected.Val)
	}

	status := "PASS"
	if !passed {
		status = "FAIL"
	}
	fmt.Fprintf(output, "  %s: %s", status, name.Val)
	if msg != "" {
		fmt.Fprintf(output, " - %s", msg)
	}
	fmt.Fprintln(output)

	results = append(results, testResult{name: name.Val, passed: passed, msg: msg})
	return meowrt.NewBool(passed)
}

// Report outputs the test summary. Calls os.Exit(1) if any test failed.
func Report(args ...meowrt.Value) meowrt.Value {
	passed := 0
	failed := 0
	skipped := 0
	for _, r := range results {
		switch {
		case r.skipped:
			skipped++
		case r.passed:
			passed++
		default:
			failed++
		}
	}

	fmt.Fprintln(output)
	skips := ""
	if skipped > 0 {
		skips = fmt.Sprintf(" (%d skipped)", skipped)
	}
	if failed == 0 {
		fmt.Fprintln(output, meowrt.Say(fmt.Sprintf("All %d tests passed%s, nya~!", passed, skips)))
	} else {
		fmt.Fprintln(output, meowrt.Say(fmt.Sprintf("%d passed, %d failed%s, nya~", passed, failed, skips)))
	}

	if failed > 0 {
		exitFn(1)
	}
	return meowrt.NewNil()
}
