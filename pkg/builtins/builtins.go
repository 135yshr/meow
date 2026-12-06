// Package builtins names the functions a Meow program may call without a
// `nab`, and says how many arguments each of them takes, which Go function
// generated code calls for it, what the interpreter runs for it, and whether a
// pure function may call it.
//
// All of that is written down once, here, because three components need it
// and each of them used to keep its own copy: `pkg/checker` decides
// which names a program may write, `pkg/codegen` turns a name into a call on a
// `runtime/*` function, and `pkg/interpreter` runs one for the playground. A
// name in one table and not another type-checks and then dies at run time —
// that is what #140 and #141 were — and an arity in one and not another is the
// same failure a step later, which is what #155 was.
package builtins

import (
	"maps"
	"slices"

	meow "github.com/135yshr/meow/runtime/meowrt"
	meowtest "github.com/135yshr/meow/runtime/testing"
)

// Variadic is the arity of a builtin that takes what it is given and decides
// for itself whether that was enough. `nya` prints however many values it is
// handed; `judge` takes a condition and an optional message.
const Variadic = -1

// Purity says whether a builtin has side effects: a pure function may call
// only the builtins rated Pure.
type Purity int

const (
	// Pure builtins have no side effects.
	Pure Purity = iota
	// Impure builtins perform I/O or leave by a route other than returning.
	Impure
)

// Builtin is everything the compiler knows about one builtin.
type Builtin struct {
	// Name is the builtin's canonical name: the one meow writes, and the one
	// every stage after the checker sees. A dialect may spell it differently
	// (pkg/dialect); the checker turns that spelling into this name.
	Name string
	// Arity is how many arguments it takes, or [Variadic].
	Arity int
	// Go is the Go function generated code calls.
	Go string
	// Run is that same function, for the interpreter to call. It is the
	// runtime's own function rather than a second reading of it.
	Run func(args ...meow.Value) meow.Value
	// Purity says whether a pure function may call it.
	Purity Purity
}

func variadic(name, goName string, fn func(...meow.Value) meow.Value, p Purity) Builtin {
	return Builtin{Name: name, Arity: Variadic, Go: goName, Run: fn, Purity: p}
}

func unary(name, goName string, fn func(meow.Value) meow.Value, p Purity) Builtin {
	return Builtin{Name: name, Arity: 1, Go: goName, Purity: p,
		Run: func(a ...meow.Value) meow.Value { return fn(a[0]) }}
}

func binary(name, goName string, fn func(a, b meow.Value) meow.Value, p Purity) Builtin {
	return Builtin{Name: name, Arity: 2, Go: goName, Purity: p,
		Run: func(a ...meow.Value) meow.Value { return fn(a[0], a[1]) }}
}

func ternary(name, goName string, fn func(a, b, c meow.Value) meow.Value, p Purity) Builtin {
	return Builtin{Name: name, Arity: 3, Go: goName, Purity: p,
		Run: func(a ...meow.Value) meow.Value { return fn(a[0], a[1], a[2]) }}
}

// table is the one table. Every count below is checked against the real Go
// signature by `testdata/builtin_value_arity`, which names each builtin as a
// value and lets `go build` disagree if a number here is wrong. Run is built
// by the same helper as the count, so it cannot take a different number.
var table = index(
	variadic("nya", "meow.Nya", meow.Nya, Impure),
	variadic("scram", "meow.Scram", meow.Scram, Impure),
	// seed marks one entry of a fuzz corpus. `meow test -fuzz` reads the calls
	// off the AST before a body is generated and everywhere else compiles one
	// to catnap, so nothing here ever counts its arguments.
	variadic("seed", "meow.Seed", meow.Seed, Impure),
	// The assertions take a condition (or a pair of values) and an optional
	// message, so the count is theirs to judge rather than ours.
	variadic("judge", "meow_testing.Judge", meowtest.Judge, Impure),
	variadic("expect", "meow_testing.Expect", meowtest.Expect, Impure),
	variadic("refuse", "meow_testing.Refuse", meowtest.Refuse, Impure),
	// betray runs a function and passes when it breaks a contract, answering
	// with the report of the break. It is the one way a program looks at a
	// defect, which nothing else can catch, so it belongs to tests; it is not
	// refused elsewhere, the way judge is not.
	unary("betray", "meow_testing.Betray", meowtest.Betray, Impure),

	unary("len", "meow.Len", meow.Len, Pure),
	unary("head", "meow.Head", meow.Head, Pure),
	unary("tail", "meow.Tail", meow.Tail, Pure),
	unary("to_int", "meow.ToInt", meow.ToInt, Pure),
	unary("fluff", "meow.ToFloat", meow.ToFloat, Pure),
	unary("voice", "meow.ToString", meow.ToString, Pure),
	// voice, fluff, chew_int, chew_float and clip are meow's spellings of
	// Whisker's five conversions (toString, toFloat, parseInt, parseFloat,
	// truncate).
	unary("chew_int", "meow.ParseInt", meow.ParseInt, Pure),
	unary("chew_float", "meow.ParseFloat", meow.ParseFloat, Pure),
	unary("clip", "meow.Truncate", meow.Truncate, Pure),
	unary("to_bytes", "meow.ToBytes", meow.ToBytes, Pure),
	unary("to_runes", "meow.ToRunes", meow.ToRunes, Pure),
	unary("upper", "meow.Upper", meow.Upper, Pure),
	unary("lower", "meow.Lower", meow.Lower, Pure),
	unary("trim", "meow.Trim", meow.Trim, Pure),
	unary("sort", "meow.Sort", meow.Sort, Pure),
	unary("reverse", "meow.Reverse", meow.Reverse, Pure),
	// scent lists a basket's keys in sorted order, the one way to walk a basket.
	unary("scent", "meow.Keys", meow.Keys, Pure),

	binary("append", "meow.Append", meow.Append, Pure),
	// stalk is head with a condition: Some of the first element the function
	// answers true for, or None.
	binary("stalk", "meow.Find", meow.Find, Pure),
	// settle takes the value out of an Option, or of a Result, or the default
	// for None and for Err.
	// snag reads a basket by key as an Option: Some(value), or None when the
	// key is absent. Indexing an absent key is a defect.
	binary("snag", "meow.Get", meow.Get, Pure),
	binary("settle", "meow.UnwrapOr", meow.UnwrapOr, Pure),
	binary("pace", "meow.Range", meow.Range, Pure),
	// prowl exists to run effects: a call of it is never dropped or reordered.
	binary("prowl", "meow.Each", meow.Each, Impure),
	binary("knead", "meow.FlatMap", meow.FlatMap, Pure),
	// sift splits a litter of landing values into the values of the landed ones
	// and the errors of the tumbled ones, in order: a tuple of two litters.
	unary("sift", "meow.Sift", meow.Sift, Pure),
	binary("lick", "meow.Lick", meow.Lick, Pure),
	binary("picky", "meow.Picky", meow.Picky, Pure),
	binary("whiff", "meow.Whiff", meow.Whiff, Pure),
	binary("track", "meow.Track", meow.Track, Pure),
	binary("shred", "meow.Shred", meow.Shred, Pure),
	binary("tangle", "meow.Tangle", meow.Tangle, Pure),
	binary("pad", "meow.Pad", meow.Pad, Pure),
	binary("round", "meow.Round", meow.Round, Pure),

	ternary("curl", "meow.Curl", meow.Curl, Pure),
	ternary("nibble", "meow.Nibble", meow.Nibble, Pure),
	ternary("replace", "meow.Replace", meow.Replace, Pure),
)

func index(bs ...Builtin) map[string]Builtin {
	m := make(map[string]Builtin, len(bs))
	for _, b := range bs {
		m[b.Name] = b
	}
	return m
}

// Lookup returns the builtin of that canonical name.
func Lookup(name string) (Builtin, bool) {
	b, ok := table[name]
	return b, ok
}

// Known reports whether name is a builtin.
func Known(name string) bool {
	_, ok := table[name]
	return ok
}

// Arity answers how many arguments the builtin of that name takes, and whether
// there is such a builtin at all. A [Variadic] count means the builtin decides
// for itself.
func Arity(name string) (int, bool) {
	b, ok := table[name]
	return b.Arity, ok
}

// Names lists every builtin, in order.
func Names() []string {
	return slices.Sorted(maps.Keys(table))
}

// Wrong reports whether a call of the builtin `name` with `got` arguments is
// the wrong number, and what the right number is. A name that is not a builtin
// and a builtin that counts for itself are both reported as fine, since
// neither is this table's to refuse.
func Wrong(name string, got int) (want int, wrong bool) {
	b, ok := table[name]
	if !ok || b.Arity == Variadic || b.Arity == got {
		return b.Arity, false
	}
	return b.Arity, true
}
