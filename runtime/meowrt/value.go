package meowrt

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Value is the core interface for all Meow values.
type Value interface {
	Type() string
	String() string
	IsTruthy() bool
}

// Origin is a value that remembers the Go value it was read out of.
//
// What the bridge reads, it also keeps. A record read into a basket, a
// time.Time read as its text, a time.Duration read as a count of nanoseconds:
// the reading is what gives each of them a shape a Meow program can use, and
// the keeping is what leaves them still callable, and still passable as
// themselves.
//
// Without it the rule runs backwards, and the more of a type Meow can read the
// less of it is reachable: a url.URL could be read field by field but never
// asked for its .string(), while a *strings.Replacer, having nothing to read at
// all, could be called on freely.
//
// Only what the bridge read has an origin. A basket a program wrote itself
// remembers nothing, and a value cannot be changed once made, so what is
// remembered cannot fall out of step with what was read out of it.
type Origin interface {
	// Origin is the Go value this was read out of, or nil for a value that was
	// not read out of one.
	Origin() any
}

// origin is embedded in each kind of value the bridge reads a Go value into.
type origin struct{ from any }

// Origin is the Go value this was read out of, or nil for a value that was not
// read out of one.
func (o origin) Origin() any { return o.from }

// Int represents an integer value.
type Int struct {
	Val int64
	origin
}

// NewInt creates a new Int value.
func NewInt(v int64) *Int     { return &Int{Val: v} }
func (i *Int) Type() string   { return "Int" }
func (i *Int) String() string { return fmt.Sprintf("%d", i.Val) }
func (i *Int) IsTruthy() bool { return i.Val != 0 }

// Float represents a floating-point value.
type Float struct {
	Val float64
	origin
}

// NewFloat creates a new Float value.
func NewFloat(v float64) *Float { return &Float{Val: v} }
func (f *Float) Type() string   { return "Float" }
func (f *Float) String() string { return fmt.Sprintf("%g", f.Val) }
func (f *Float) IsTruthy() bool { return f.Val != 0 }

// String represents a string value.
type String struct {
	Val string
	origin
}

// NewString creates a new String value.
func NewString(v string) *String { return &String{Val: v} }
func (s *String) Type() string   { return "String" }
func (s *String) String() string { return s.Val }
func (s *String) IsTruthy() bool { return s.Val != "" }

// Bool represents a boolean value.
type Bool struct {
	Val bool
	origin
}

// NewBool creates a new Bool value.
func NewBool(v bool) *Bool     { return &Bool{Val: v} }
func (b *Bool) Type() string   { return "Bool" }
func (b *Bool) String() string { return fmt.Sprintf("%t", b.Val) }
func (b *Bool) IsTruthy() bool { return b.Val }

// UnitValue is the unit value, written (): what a call that has nothing to say
// answers with, and what a Go nil or a JSON null arrives as. There is one
// value of the type, and it prints as ().
type UnitValue struct{}

// NewUnit creates a new UnitValue.
func NewUnit() *UnitValue           { return &UnitValue{} }
func (n *UnitValue) Type() string   { return "Unit" }
func (n *UnitValue) String() string { return "()" }
func (n *UnitValue) IsTruthy() bool { return false }

// Func represents a function value.
type Func struct {
	// Name is the function name for display purposes.
	Name string
	// Fn is the underlying Go function implementation.
	Fn func(args ...Value) Value
	// Arity is the number of expected arguments. -1 means variadic (no currying).
	Arity int
}

// NewFunc creates a new Func value with the given name and implementation.
// The function is variadic (Arity -1) and will not be auto-curried.
// Passing a nil fn is a programmer error (not a runtime Meow error),
// so it still panics — this is internal API contract, not Meow-level semantics.
func NewFunc(name string, fn func(args ...Value) Value) *Func {
	if fn == nil {
		panic("meowrt: NewFunc called with nil fn (internal contract violation)")
	}
	return &Func{Name: name, Fn: fn, Arity: -1}
}

// NewFuncWithArity creates a new Func value with a fixed arity.
// When called with fewer arguments than arity, the function is automatically
// partially applied (curried).
// Passing a nil fn is a programmer error (internal contract violation).
func NewFuncWithArity(name string, arity int, fn func(args ...Value) Value) *Func {
	if fn == nil {
		panic("meowrt: NewFuncWithArity called with nil fn (internal contract violation)")
	}
	return &Func{Name: name, Fn: fn, Arity: arity}
}

// PartialApply creates a new function that captures the given arguments and
// waits for the remaining ones. The returned function's arity is reduced
// by the number of supplied arguments.
func PartialApply(fn *Func, args ...Value) *Func {
	remaining := fn.Arity - len(args)
	name := fmt.Sprintf("<partial %s %d/%d>", fn.Name, len(args), fn.Arity)
	return NewFuncWithArity(name, remaining, func(moreArgs ...Value) Value {
		allArgs := make([]Value, 0, len(args)+len(moreArgs))
		allArgs = append(allArgs, args...)
		allArgs = append(allArgs, moreArgs...)
		if fn.Arity > 0 && len(allArgs) < fn.Arity {
			return PartialApply(fn, allArgs...)
		}
		return fn.Fn(allArgs...)
	})
}

func (f *Func) Type() string   { return "Func" }
func (f *Func) String() string { return fmt.Sprintf("<%s %s>", Word("meow"), f.Name) }
func (f *Func) IsTruthy() bool { return true }

// Call invokes the function with the given arguments.
func (f *Func) Call(args ...Value) Value {
	return f.Fn(args...)
}

// Furball represents an error value. Errors raised by hiss(), failed runtime
// helpers, and propagated values all use *Furball.
//
// It is a value like any other: nothing passes one on by itself, `?` does.
type Furball struct {
	Message string
	// Raised marks a Furball the program raised itself (fail): its message is
	// the program's own words after the runtime's "Hiss!", so only that
	// "Hiss!" is put in the dialect's voice when it prints.
	Raised bool
	// Payload is the user-defined value (a variant, a struct or a collar) the
	// program failed with: fail(BadDigit("x")). A constructor pattern in match
	// is tried against it, so a handler can tell one kind of error from
	// another. It is nil for an error that carries only a message, which is
	// every error the runtime raises itself. Message is empty for such an
	// error until Msg writes it.
	Payload Value
}

func (e *Furball) Type() string   { return Word("Furball") }
func (e *Furball) String() string { return e.said(e.Msg()) }

// Msg is the message of e, which is what it prints and what an unhandled one
// reports.
//
// A structured error has no message until one is asked for: its Message is
// empty and the message is written from the value it carries, so an error that
// is caught and never printed costs no formatting of a value that may be large.
// Read Msg, not Message, wherever a message is needed.
func (e *Furball) Msg() string {
	if e.Message == "" && e.Payload != nil {
		return structuredMessage(e.Payload)
	}
	return e.Message
}

// said is text, a message of e's, in the program's dialect's voice.
func (e *Furball) said(text string) string {
	if e.Raised {
		return sayRaised(text)
	}
	return Say(text)
}

// IsTruthy is a defect: a failure is neither true nor false, so a program that
// tests one has not handled it. Handle it with ? or ~> before it is a condition.
func (e *Furball) IsTruthy() bool {
	Defect("Hiss! a failure cannot be used as a condition (it said: %s); handle it with ? or ~> first, nya~", e.Msg())
	return false
}

// List represents a list value.
type List struct {
	// Items is the slice of values in the list.
	Items []Value
	// bytes marks a list made from bytes — what to_bytes returns, and what a Go
	// []byte is read as — so that string can turn it back into text. Its
	// elements are plain ints; the mark is no type, it is only remembered from
	// where the list came, and a list made of it (tail, map, ...) is unmarked.
	bytes bool
	origin
}

// NewBytes makes a list of the ints 0 to 255 that spell p. string reads it
// back as text.
func NewBytes(p []byte) *List {
	items := make([]Value, len(p))
	for i, b := range p {
		items[i] = NewInt(int64(b))
	}
	return &List{Items: items, bytes: true}
}

// asBytes reads a list made from bytes back as them. It reports false for an
// empty list, which is ambiguous, and for any list not made from bytes.
func (l *List) asBytes() ([]byte, bool) {
	if !l.bytes || len(l.Items) == 0 {
		return nil, false
	}
	out := make([]byte, len(l.Items))
	for i, v := range l.Items {
		n, ok := v.(*Int)
		if !ok || n.Val < 0 || n.Val > 255 {
			return nil, false
		}
		out[i] = byte(n.Val)
	}
	return out, true
}

// NewList creates a new List value from the given items.
func NewList(items ...Value) *List {
	return &List{Items: items}
}

func (l *List) Type() string   { return "List" }
func (l *List) IsTruthy() bool { return len(l.Items) > 0 }
func (l *List) String() string {
	parts := make([]string, len(l.Items))
	for i, v := range l.Items {
		parts[i] = v.String()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// Len returns the number of items in the list.
func (l *List) Len() int {
	return len(l.Items)
}

// Get returns the item at the given index. An index out of range is a defect.
func (l *List) Get(index int) Value {
	if index < 0 || index >= len(l.Items) {
		return Defect("Hiss! Index %d out of range, nya~", index)
	}
	return l.Items[index]
}

// Kitty represents a user-defined struct value.
type Kitty struct {
	TypeName   string
	FieldNames []string
	Fields     map[string]Value
	// Sum names the sum kitty this value is a variant of, and is empty for a
	// struct kitty or a collar. TypeName is then the variant's own name.
	Sum string
}

// isCollar reports whether k is a collar: a one-field wrapper whose field is
// named "value" (that is how generated code and the interpreter build one). A
// variant of a sum kitty is never one, whatever its field is called.
func (k *Kitty) isCollar() bool {
	return k.Sum == "" && len(k.FieldNames) == 1 && k.FieldNames[0] == "value"
}

// NewKitty creates a new Kitty value, returning a Value that is either
// the constructed Kitty or a Furball if the argument count does not match
// the field count (or if any argument is itself a Furball).
func NewKitty(typeName string, fieldNames []string, args ...Value) Value {
	if len(args) != len(fieldNames) {
		return Defect("Hiss! %s expects %d fields but got %d, nya~", typeName, len(fieldNames), len(args))
	}
	fields := make(map[string]Value, len(fieldNames))
	for i, name := range fieldNames {
		fields[name] = args[i]
	}
	return &Kitty{TypeName: typeName, FieldNames: fieldNames, Fields: fields}
}

// NewVariant creates a value of one variant of a sum kitty. Like NewKitty it
// answers with a Furball when the argument count is wrong or an argument is
// itself a Furball.
func NewVariant(sum, variant string, fieldNames []string, args ...Value) Value {
	v := NewKitty(variant, fieldNames, args...)
	if k, ok := v.(*Kitty); ok {
		k.Sum = sum
	}
	return v
}

// UpdateKitty is the non-destructive update { base | name: value, ... }: a copy
// of base with the named fields replaced. base is left as it was. A field the
// value does not have is a defect, as is a base that is not a kitty. A failure
// as the base is handed on, as a member read does.
func UpdateKitty(base Value, names []string, vals ...Value) Value {
	if f, failed := base.(*Furball); failed {
		return f
	}
	k, ok := base.(*Kitty)
	if !ok {
		return Defect("Hiss! Cannot update a field of a %s, nya~", base.Type())
	}
	fields := make(map[string]Value, len(k.Fields))
	for name, v := range k.Fields {
		fields[name] = v
	}
	for i, name := range names {
		if _, has := fields[name]; !has {
			return Defect("Hiss! %s has no field %s, nya~", k.TypeName, name)
		}
		fields[name] = vals[i]
	}
	return &Kitty{TypeName: k.TypeName, FieldNames: k.FieldNames, Fields: fields, Sum: k.Sum}
}

// Compose is `first >> second`: a function of one argument that gives
// second(first(x)). A failure that first gives is the answer, as the first
// stage of a pipe's would be. Both have to be functions, which is a defect to
// say otherwise.
func Compose(first, second Value) Value {
	for _, f := range []Value{first, second} {
		if fail, failed := f.(*Furball); failed {
			return fail
		}
		if _, ok := f.(*Func); !ok {
			return Defect("Hiss! Cannot compose a %s, only functions, nya~", f.Type())
		}
	}
	return NewFuncWithArity("composed", 1, func(args ...Value) Value {
		mid := Call(first, args...)
		if f, failed := mid.(*Furball); failed {
			return f
		}
		return Call(second, mid)
	})
}

func (k *Kitty) Type() string   { return k.TypeName }
func (k *Kitty) IsTruthy() bool { return true }
func (k *Kitty) String() string {
	if k.Sum != "" {
		// A variant reads the way it is written: Some(3), None.
		if len(k.FieldNames) == 0 {
			return k.TypeName
		}
		parts := make([]string, len(k.FieldNames))
		for i, name := range k.FieldNames {
			parts[i] = k.Fields[name].String()
		}
		return k.TypeName + "(" + strings.Join(parts, ", ") + ")"
	}
	parts := make([]string, len(k.FieldNames))
	for i, name := range k.FieldNames {
		parts[i] = name + ": " + k.Fields[name].String()
	}
	return k.TypeName + "{" + strings.Join(parts, ", ") + "}"
}

// GetField returns the value of a field by name. Returns a Furball if the
// field does not exist.
func (k *Kitty) GetField(name string) Value {
	v, ok := k.Fields[name]
	if !ok {
		return Defect("Hiss! %s has no field %s, nya~", k.TypeName, name)
	}
	return v
}

// Map represents a map value with string keys.
type Map struct {
	Items map[string]Value
	// A record like aws.Config is a basket by its shape and a handle by its
	// use: its fields are worth reading, and it is worth passing whole to the
	// next call, which cannot be done by building it again out of what was read
	// — an interface field is a thing, not a shape. Its origin is what lets it
	// be both. See Origin.
	origin
}

// NewMap creates a new Map value from the given items.
func NewMap(items map[string]Value) *Map {
	return &Map{Items: items}
}

func (m *Map) Type() string   { return "Map" }
func (m *Map) IsTruthy() bool { return len(m.Items) > 0 }

// String writes a basket by its keys in order.
//
// A basket has no order of its own — nothing is written down about which key
// came first — so the only order it can be shown in that is the same twice is
// one worked out from the keys themselves. Reading a basket over a Go map
// otherwise printed differently from one run to the next, which nya cannot do
// and a test that reads its output cannot live with. ToJSON has sorted for the
// same reason.
func (m *Map) String() string {
	keys := make([]string, 0, len(m.Items))
	for k := range m.Items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(m.Items))
	for _, k := range keys {
		parts = append(parts, k+": "+m.Items[k].String())
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// Get returns the value for the given key and whether it was found.
func (m *Map) Get(key string) (Value, bool) {
	v, ok := m.Items[key]
	return v, ok
}

// ToJSON serializes a Value to its JSON string representation.
// On failure (unsupported type or Furball input) it returns the JSON-encoded
// error message string, prefixed with the Hiss marker. Callers that need to
// distinguish errors from valid JSON should use ToJSONValue.
func ToJSON(v Value) string {
	switch val := v.(type) {
	case *String:
		b, _ := json.Marshal(val.Val)
		return string(b)
	case *Int:
		return fmt.Sprintf("%d", val.Val)
	case *Float:
		return fmt.Sprintf("%g", val.Val)
	case *Bool:
		if val.Val {
			return "true"
		}
		return "false"
	case *UnitValue:
		return "null"
	case *List:
		parts := make([]string, len(val.Items))
		for i, item := range val.Items {
			parts[i] = ToJSON(item)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case *Map:
		keys := make([]string, 0, len(val.Items))
		for k := range val.Items {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(val.Items))
		for _, k := range keys {
			kb, _ := json.Marshal(k)
			parts = append(parts, string(kb)+":"+ToJSON(val.Items[k]))
		}
		return "{" + strings.Join(parts, ",") + "}"
	case *Kitty:
		parts := make([]string, len(val.FieldNames))
		for i, name := range val.FieldNames {
			kb, _ := json.Marshal(name)
			parts[i] = string(kb) + ":" + ToJSON(val.Fields[name])
		}
		return "{" + strings.Join(parts, ",") + "}"
	case *Furball:
		b, _ := json.Marshal(val.Msg())
		return string(b)
	default:
		b, _ := json.Marshal(fmt.Sprintf("Hiss! cannot serialize %s to JSON, nya~", v.Type()))
		return string(b)
	}
}

// TryAsInt extracts an int64 from a Value, returning a Furball on type mismatch.
func TryAsInt(v Value) (int64, *Furball) {
	if f, ok := v.(*Furball); ok {
		return 0, f
	}
	if i, ok := v.(*Int); ok {
		return i.Val, nil
	}
	if v == nil {
		return 0, &Furball{Message: "Hiss! expected int but got nil, nya~"}
	}
	return 0, &Furball{Message: fmt.Sprintf("Hiss! expected int but got %s, nya~", v.Type())}
}

// TryAsFloat extracts a float64 from a Value, returning a Furball on type mismatch.
func TryAsFloat(v Value) (float64, *Furball) {
	if fb, ok := v.(*Furball); ok {
		return 0, fb
	}
	if f, ok := v.(*Float); ok {
		return f.Val, nil
	}
	if v == nil {
		return 0, &Furball{Message: "Hiss! expected float but got nil, nya~"}
	}
	return 0, &Furball{Message: fmt.Sprintf("Hiss! expected float but got %s, nya~", v.Type())}
}

// TryAsString extracts a string from a Value, returning a Furball on type mismatch.
func TryAsString(v Value) (string, *Furball) {
	if f, ok := v.(*Furball); ok {
		return "", f
	}
	if s, ok := v.(*String); ok {
		return s.Val, nil
	}
	if v == nil {
		return "", &Furball{Message: "Hiss! expected string but got nil, nya~"}
	}
	return "", &Furball{Message: fmt.Sprintf("Hiss! expected string but got %s, nya~", v.Type())}
}

// TryAsList extracts a *List from a Value, returning a Furball on type mismatch.
func TryAsList(v Value) (*List, *Furball) {
	if f, ok := v.(*Furball); ok {
		return nil, f
	}
	if l, ok := v.(*List); ok {
		return l, nil
	}
	if v == nil {
		return nil, &Furball{Message: "Hiss! expected list but got nil, nya~"}
	}
	return nil, &Furball{Message: fmt.Sprintf("Hiss! expected list but got %s, nya~", v.Type())}
}

// TryAsBool extracts a bool from a Value, returning a Furball on type mismatch.
func TryAsBool(v Value) (bool, *Furball) {
	if f, ok := v.(*Furball); ok {
		return false, f
	}
	if b, ok := v.(*Bool); ok {
		return b.Val, nil
	}
	if v == nil {
		return false, &Furball{Message: "Hiss! expected bool but got nil, nya~"}
	}
	return false, &Furball{Message: fmt.Sprintf("Hiss! expected bool but got %s, nya~", v.Type())}
}

// AsInt extracts an int64 from a Value. A Furball input or a type mismatch is
// a defect, so callers that haven't handled a result can't silently receive a
// zero value.
func AsInt(v Value) int64 {
	n, f := TryAsInt(v)
	if f != nil {
		panicWith(f)
	}
	return n
}

// AsFloat extracts a float64 from a Value. Panics on Furball input or
// type mismatch (see AsInt for the rationale).
func AsFloat(v Value) float64 {
	n, f := TryAsFloat(v)
	if f != nil {
		panicWith(f)
	}
	return n
}

// AsString extracts a string from a Value. Panics on Furball input or
// type mismatch (see AsInt for the rationale).
func AsString(v Value) string {
	s, f := TryAsString(v)
	if f != nil {
		panicWith(f)
	}
	return s
}

// AsBool extracts a bool from a Value. Panics on Furball input or type
// mismatch (see AsInt for the rationale).
func AsBool(v Value) bool {
	b, f := TryAsBool(v)
	if f != nil {
		panicWith(f)
	}
	return b
}

// BuiltinFunc wraps a runtime builtin as the value a program gets when it
// names one rather than calling it.
//
// A builtin is a plain Go function of a fixed arity, which nothing holding a
// meow.Value can be handed. Generated code supplies that shape here along with
// the count the builtin takes, so the count is checked before the arguments
// are unpacked — a direct call has the Go compiler for that, and a value
// called through this does not. An arity below zero means the builtin takes
// what it is given.
func BuiltinFunc(name string, arity int, fn func(args ...Value) Value) *Func {
	return NewFunc(name, func(args ...Value) Value {
		if arity >= 0 && len(args) != arity {
			return Defect("Hiss! %s requires %d argument(s), got %d, nya~", name, arity, len(args))
		}
		return fn(args...)
	})
}

// panicWith ends the program for a value that is not the type it was read as:
// a result where a value was needed, or the wrong kind of value. It is a
// defect, which no program can catch.
func panicWith(f *Furball) {
	Defect("%s", f.Msg())
}
