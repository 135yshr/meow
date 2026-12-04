package meowrt

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// A broken contract is a defect, not an error.
//
// An error is what the world outside the program does to it, and a correct
// program meets errors: a missing file, text that is not a number. A contract
// is the program's own promise about itself, so a clause that does not hold
// means a function was called wrongly (beg) or answered wrongly (vow), and
// there is no correct program in which that happens. Handling it would turn a
// bug into a default value, so nothing in the language handles it: it is not a
// Furball, `~>` and `gag` let it past, is_furball never sees it, and the run
// ends with the report and exit status 3.
//
// It travels as a panic carrying a *Violation, in boxed and typed code alike,
// because a panic is the one way out that no Furball-shaped check stops. The
// places that recover a panic — Gag, the reflection bridge — pass it on, and
// RunMain, the test runner and the playground are the places that end at it.

// Violation kinds, in meow's words: a beg is a precondition and a vow a
// postcondition. Whisker's requires and ensures are the same two, spelled by
// the dialect's word table.
const (
	KindBeg = "beg"
	KindVow = "vow"
)

// ExitContract is the status a program that broke a contract ends with. 1 is an
// error nothing handled, and 2 is left alone because Go's own runtime ends a
// program with it for a panic that is nobody's report.
const ExitContract = 3

// valueWidth is how many characters of one value a report shows.
const valueWidth = 80

// Violation is a broken contract clause: the report of a defect.
type Violation struct {
	// Kind is KindBeg or KindVow.
	Kind string
	// Function is the function whose contract it is.
	Function string
	// Clause is the clause as the program wrote it, in the program's own words:
	// meow's `prey`, Whisker's `result`.
	Clause string
	// Names and Values are the names the clause mentions that have a value to
	// show — the function's parameters, and the returned value for a vow — in
	// the order the clause meets them, and what each held.
	Names  []string
	Values []Value
	// Position is who is answerable: where the function was called from for a
	// beg, where the function is for a vow.
	Position string
}

func (v *Violation) Error() string { return v.Report() }

// Violated panics with the Violation of a clause that did not hold. kv are the
// names and values to report, alternating: "lo", lo, "hi", hi. For a beg the
// position is the call site the callee was handed (see Site), or the statement
// that was running when none was.
func Violated(kind, fn, clause, pos string, kv ...any) {
	v := &Violation{Kind: kind, Function: fn, Clause: clause, Position: pos}
	for i := 0; i+1 < len(kv); i += 2 {
		name, _ := kv[i].(string)
		val, _ := kv[i+1].(Value)
		if val == nil {
			val = NewNil()
		}
		v.Names = append(v.Names, name)
		v.Values = append(v.Values, val)
	}
	if v.Position == "" {
		v.Position = Where()
	}
	panic(v)
}

// site is the position of the call about to enter a function that has a
// contract. See Site.
var site string

// Site notes where a call is made from and hands back v untouched. Generated
// code wraps the last argument of a call to a function with a contract in it,
// so that it runs after every argument has been worked out and just before the
// function is entered, and the function's checks read it with TakeSite.
//
// Without it a beg could only report the statement the call is in, which is the
// right line and the wrong column for `nya(clamp(1, 5, 2))`.
func Site[T any](pos string, v T) T {
	site = pos
	return v
}

// CallAt is Site for a call with no argument to wrap: it notes where the call
// is made from, then makes it.
func CallAt[T any](pos string, f func() T) T {
	site = pos
	return f()
}

// NoteSite is Site for a caller that has no argument to wrap, the interpreter.
func NoteSite(pos string) { site = pos }

// TakeSite is the position the call entering the function was made from: the
// one Site noted, once, or where the program was when nothing was noted, as a
// call by value or through a pipe is.
func TakeSite() string {
	s := site
	site = ""
	if s == "" {
		return Where()
	}
	return s
}

// KindWord is the word the program's dialect writes the kind with: beg and vow
// in meow, requires and ensures in Whisker.
func (v *Violation) KindWord() string { return Word(v.Kind) }

// Msg is what was broken, in the program's voice and without the position.
//
// meow says it as a cat would, and says whose fault it is by how it says it: a
// beg that was ignored is the caller's, a vow that was broken the function's.
// A dialect with a plain voice (it renames Yowl!) names the clause instead.
func (v *Violation) Msg() string {
	if plain, ok := words["Yowl!"]; ok && plain != "Yowl!" {
		return fmt.Sprintf("%s %s %s %s", plain, v.Function, v.KindWord(), v.Clause)
	}
	if v.Kind == KindBeg {
		return fmt.Sprintf("Yowl! %s's %s was ignored: %s, nya~", v.Function, v.KindWord(), v.Clause)
	}
	return fmt.Sprintf("Yowl! %s broke its %s: %s, nya~", v.Function, v.KindWord(), v.Clause)
}

// Report is the whole report as it is printed: the position and the message,
// then each value on a line of its own, cut to a width a terminal can read.
func (v *Violation) Report() string {
	var b strings.Builder
	if v.Position != "" {
		b.WriteString(v.Position)
		b.WriteString(": ")
	}
	b.WriteString(v.Msg())
	for i, name := range v.Names {
		b.WriteString("\n  ")
		b.WriteString(name)
		b.WriteString(" = ")
		b.WriteString(Shorten(v.Values[i]))
	}
	return b.String()
}

// Shorten is a value as a report shows it: a string quoted, and anything longer
// than 80 characters cut there and ended with …. The value itself, in the
// report's values field, is never cut.
func Shorten(val Value) string {
	var s string
	if str, ok := val.(*String); ok {
		s = strconv.Quote(str.Val)
	} else {
		s = val.String()
	}
	if r := []rune(s); len(r) > valueWidth {
		return string(r[:valueWidth]) + "…"
	}
	return s
}

// Value is the report as a value a program can read, which `betray` and
// `assert_violates` hand back: a kitty of the five fields, kind, function,
// clause, position as strings and values as a basket from each name to what it
// held, whole.
func (v *Violation) Value() Value {
	items := make(map[string]Value, len(v.Names))
	for i, name := range v.Names {
		items[name] = v.Values[i]
	}
	return NewKitty(Word("ContractViolation"),
		[]string{"kind", "function", "clause", "values", "position"},
		NewString(v.KindWord()), NewString(v.Function), NewString(v.Clause),
		NewMap(items), NewString(v.Position))
}

// AsViolation reports whether a recovered panic is a broken contract.
func AsViolation(r any) (*Violation, bool) {
	v, ok := r.(*Violation)
	return v, ok
}

// reportAndExit ends the program with a report: through the same hook Scram
// uses, so that a test can stand in for the process.
func reportAndExit(v *Violation) {
	fmt.Fprintln(os.Stderr, v.Report())
	exit(ExitContract)
}
