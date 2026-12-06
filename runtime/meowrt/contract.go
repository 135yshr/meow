package meowrt

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A broken contract is a defect, not an error.
//
// An error is what the world outside the program does to it, and a correct
// program meets errors: a missing file, text that is not a number. A contract
// is the program's own promise about itself, so a clause that does not hold
// means a function was called wrongly (beg) or answered wrongly (vow), and
// there is no correct program in which that happens. Handling it would turn a
// bug into a default value, so nothing in the language handles it: it is not a
// Furball, nothing that handles a failure (`?`, a match on a Result) lets it
// past, and the run ends with the report and exit status 3.
//
// It travels as a panic carrying a *Violation, in boxed and typed code alike,
// because a panic is the one way out that no Furball-shaped check stops. The
// place that recovers a panic — the reflection bridge — passes it on, and
// RunMain, the test runner and the playground are the places that end at it.

// Violation kinds, in meow's words: a beg is a precondition and a vow a
// postcondition. Whisker's requires and ensures are the same two, spelled by
// the dialect's word table.
const (
	KindBeg = "beg"
	KindVow = "vow"
	// KindDefect is a defect that is not a contract: an operation that cannot
	// be done (a division by zero, an index out of range) or a builtin that was
	// misused. It is reported and ends the program the way a broken contract
	// does, with status 3, and nothing catches it.
	KindDefect = "defect"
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
	// Message is the whole message of a KindDefect, which has no clause.
	Message string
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
			val = NewUnit()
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
	if v.Kind == KindDefect {
		return Say(v.Message)
	}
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

// Shorten is a value as a report shows it: on one line, with a string quoted
// and every control character written out, cut at 80 characters and ended with
// …. A string that was cut is closed first, so what is shown is well formed. The
// value itself, in the report's values field, is never cut.
//
// The value is written only as far as the line needs: the rest of a huge list
// or string is never turned into text.
func Shorten(val Value) string {
	c := &clipper{max: valueWidth}
	c.value(val)
	if c.cut {
		c.b.WriteString("…")
	}
	return c.b.String()
}

// clipper writes a value as a report shows it, up to a number of characters.
type clipper struct {
	b   strings.Builder
	n   int // characters written
	max int
	cut bool // the value did not fit, and writing has stopped
}

// plain writes text, one character at a time, until the line is full. A
// character that is not printable is written out as an escape.
func (c *clipper) plain(s string) {
	for _, r := range s {
		if c.cut {
			return
		}
		c.text(escapeRune(r, false))
	}
}

// text writes one character, whole or not at all.
func (c *clipper) text(s string) {
	w := utf8.RuneCountInString(s)
	if c.n+w > c.max {
		c.cut = true
		return
	}
	c.b.WriteString(s)
	c.n += w
}

// quoted writes a string in quotes, closing the quote when the string is cut.
func (c *clipper) quoted(s string) {
	if c.cut {
		return
	}
	if c.n+2 > c.max {
		c.cut = true
		return
	}
	c.b.WriteByte('"')
	c.n++
	// One character is kept back for the closing quote.
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		text := escapeRune(r, true)
		if r == utf8.RuneError && size == 1 {
			text = fmt.Sprintf(`\x%02x`, s[i])
		}
		w := utf8.RuneCountInString(text)
		if c.n+w+1 > c.max {
			c.cut = true
			break
		}
		c.b.WriteString(text)
		c.n += w
		i += size
	}
	c.b.WriteByte('"')
	c.n++
}

// value writes v the way a program writes it: strings in quotes, a list, a
// basket, a struct and a variant with their parts written the same way.
func (c *clipper) value(v Value) {
	if c.cut {
		return
	}
	switch v := v.(type) {
	case *String:
		c.quoted(v.Val)
	case *List:
		c.plain("[")
		for i, item := range v.Items {
			if c.cut {
				return
			}
			if i > 0 {
				c.plain(", ")
			}
			c.value(item)
		}
		c.plain("]")
	case *Tuple:
		c.plain("(")
		for i, item := range v.Elems {
			if c.cut {
				return
			}
			if i > 0 {
				c.plain(", ")
			}
			c.value(item)
		}
		c.plain(")")
	case *Map:
		keys := make([]string, 0, len(v.Items))
		for k := range v.Items {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		c.plain("{")
		for i, k := range keys {
			if c.cut {
				return
			}
			if i > 0 {
				c.plain(", ")
			}
			c.plain(k)
			c.plain(": ")
			c.value(v.Items[k])
		}
		c.plain("}")
	case *Kitty:
		c.kitty(v)
	default:
		c.plain(v.String())
	}
}

func (c *clipper) kitty(k *Kitty) {
	switch {
	case k.isCollar():
		c.plain(displayName(k.TypeName) + "(")
		c.value(k.Fields["value"])
		c.plain(")")
	case k.Sum != "":
		c.plain(displayName(k.TypeName))
		if len(k.FieldNames) == 0 {
			return
		}
		c.plain("(")
		for i, name := range k.FieldNames {
			if c.cut {
				return
			}
			if i > 0 {
				c.plain(", ")
			}
			c.value(k.Fields[name])
		}
		c.plain(")")
	default:
		c.plain(displayName(k.TypeName) + "{")
		for i, name := range k.FieldNames {
			if c.cut {
				return
			}
			if i > 0 {
				c.plain(", ")
			}
			c.plain(name + ": ")
			c.value(k.Fields[name])
		}
		c.plain("}")
	}
}

// escapeRune is how a character is written on a line of a report: as it is when
// it can be seen, and as an escape when it cannot, so that nothing a value holds
// ends the line or moves the cursor. In a quoted string a quote and a backslash
// are escaped too.
func escapeRune(r rune, inString bool) string {
	if unicode.IsPrint(r) && (!inString || (r != '"' && r != '\\')) {
		return string(r)
	}
	q := strconv.Quote(string(r))
	return q[1 : len(q)-1]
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

// Defect ends the program with a report: an operation that cannot be done, or a
// builtin used wrongly, is a defect in the program, not an error it can
// handle. It panics with a *Violation of kind KindDefect, so everything that
// lets a broken contract through lets this through, and RunMain, the test
// runner and the playground end at it with status 3. It has a Value result so
// that a helper can write `return Defect(...)` where it used to return a
// Furball.
func Defect(format string, args ...any) Value {
	panic(&Violation{Kind: KindDefect, Message: fmt.Sprintf(format, args...), Position: Where()})
}

// defectF is Defect for a helper whose result is a *Furball it hands on.
func defectF(format string, args ...any) *Furball {
	Defect(format, args...)
	return nil
}

// Holds reads a contract clause that is not a plain Go bool as true or false;
// like any condition it must be a bool.
// A clause that is a failure cannot be read as either, which is a defect.
func Holds(v Value) bool {
	if f, ok := v.(*Furball); ok {
		Defect("Hiss! a contract clause could not be worked out: %s", f.Msg())
	}
	return Cond(v)
}
