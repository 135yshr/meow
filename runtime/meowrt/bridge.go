package meowrt

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// The bridge between Meow values and Go ones.
//
// Reaching a Go library used to mean writing a package of wrappers by hand, in
// Go, one function at a time: read the arguments out of Meow values, call the
// thing, build a Map of the result. That is the same work every time, and it is
// work a reflection of the types can do instead.
//
// What is bridged is data — numbers, text, lists, records — and what is not is
// carried whole as an Opaque. A client, a connection, a handle goes back into
// the next call untouched, so a library does not have to be understood to be
// used.

// callTimeoutForBridge bounds a call that takes a context of its own making.
const callTimeoutForBridge = 30 * time.Second

var (
	contextType = reflect.TypeFor[context.Context]()
	errorType   = reflect.TypeFor[error]()
	timeType    = reflect.TypeFor[time.Time]()
	valueType   = reflect.TypeFor[Value]()
)

// CallGo calls a Go function with Meow values, giving back a Meow value.
//
// what names the call in anything that goes wrong, so a reader is told which
// call it was rather than which line of reflection.
//
// A function that asks for a context is given one that lasts thirty seconds
// from the call, and that does not end when the call returns: what comes back
// may hold on to it — a command made with exec.CommandContext, a request, a
// stream — and is used after. It is let go early only when the call failed,
// since nothing is left holding it then.
func CallGo(what string, fn any, args ...Value) Value {
	rv := reflect.ValueOf(fn)
	if !rv.IsValid() || rv.Kind() != reflect.Func {
		return Defect("Hiss! %s is not something that can be called, nya~", what)
	}
	if !takesContext(rv.Type()) {
		return callReflected(context.Background(), what, rv, args)
	}
	ctx, cancel := context.WithTimeout(context.Background(), callTimeoutForBridge)
	got := callReflected(ctx, what, rv, args)
	letGoIfFailed(cancel, got)
	return got
}

// takesContext reports whether a function is given a context of the bridge's
// making.
func takesContext(t reflect.Type) bool { return t.NumIn() > 0 && t.In(0) == contextType }

// letGoIfFailed ends a context once the call it was made for has failed.
func letGoIfFailed(cancel context.CancelFunc, got Value) {
	if IsErr(got) {
		cancel()
	}
}

// CallGoContext is CallGo with a context to hand to a function that takes one.
func CallGoContext(ctx context.Context, what string, fn any, args ...Value) Value {
	rv := reflect.ValueOf(fn)
	if !rv.IsValid() || rv.Kind() != reflect.Func {
		return Defect("Hiss! %s is not something that can be called, nya~", what)
	}
	return callReflected(ctx, what, rv, args)
}

// CallGoMethod calls a named method on a held Go value.
//
// This is what makes a library usable without wrapping it: hold whatever it
// hands back, then call the next thing on it by name.
func CallGoMethod(ctx context.Context, recv Value, name string, args ...Value) Value {
	o, ok := AsOpaque(recv)
	if !ok {
		return Defect("Hiss! Cannot call %s on a %s, nya~", name, recv.Type())
	}
	if o.V == nil {
		return Defect("Hiss! Cannot call %s on nothing, nya~", name)
	}
	return callMethodOn(ctx, nil, recv, o.V, o.String(), name, args)
}

// methodOf finds a method of a Go value by name, and says what to read the
// receiver as afterwards.
//
// A record held by value has the methods of its value type only, as far as
// reflection goes; Go lets a variable be called on with any of them because a
// variable has an address. So does a Meow program's, so a copy that has one
// stands in. The copy is called on and the original is left as it was, which
// is the same thing as far as a language of values can tell.
//
// A name that differs from a method's only in its capitals — RequestUri for
// RequestURI — is that method, when only one is.
func methodOf(target any, name string) (m, readAs reflect.Value, ok bool) {
	rv := reflect.ValueOf(target)
	readAs = rv
	if m = rv.MethodByName(name); m.IsValid() {
		return m, readAs, true
	}
	copied := false
	if k := rv.Kind(); k != reflect.Pointer && k != reflect.Interface && k != reflect.Invalid {
		p := reflect.New(rv.Type())
		p.Elem().Set(rv)
		if m = p.MethodByName(name); m.IsValid() {
			return m, p.Elem(), true
		}
		rv, copied = p, true
	}
	// The one method that is spelled differently, if there is exactly one.
	t := rv.Type()
	found := ""
	for method := range t.Methods() {
		if n := method.Name; strings.EqualFold(n, name) {
			if found != "" {
				return reflect.Value{}, readAs, false
			}
			found = n
		}
	}
	if found == "" {
		return reflect.Value{}, readAs, false
	}
	if copied {
		readAs = rv.Elem()
	}
	m = rv.MethodByName(found)
	return m, readAs, m.IsValid()
}

// callMethodOn calls a named method on a Go value. what names the receiver in
// anything that goes wrong, so a reader is told what it was asked of.
//
// cancel, when there is one, ends ctx; it is let go early only if the call
// failed, for the reason CallGo gives.
func callMethodOn(ctx context.Context, cancel context.CancelFunc, recv Value, target any, what, name string, args []Value) Value {
	m, readAs, ok := methodOf(target, name)
	if !ok {
		if cancel != nil {
			cancel()
		}
		return Defect("Hiss! %s has no %s, nya~", what, name)
	}
	if cancel != nil && !takesContext(m.Type()) {
		cancel()
		cancel = nil
	}
	got := callReflected(ctx, name, m, args)
	if cancel != nil {
		letGoIfFailed(cancel, got)
	}
	if IsErr(got) || !givesNothingBack(m.Type()) || hasOut(args) {
		return got
	}
	// The method ran on a copy when the copy is the one that can be addressed,
	// and it is the copy that changed: the handle held still says what it did.
	// A method that can fail answers an Ok of that.
	var back Value
	if readAs.CanAddr() {
		back = fromGo(readAs)
	} else {
		back = whatItWasCalledOn(recv, readAs)
	}
	if returnsError(m.Type()) {
		return Ok(back)
	}
	return back
}

// returnsError reports whether a Go function's last result is an error: such a
// call answers a Result[T, String], with the text of the error, err.Error(), as
// the Err. A function that returns only an error answers a Result[Unit, String],
// and a method that does answers an Ok of the receiver.
func returnsError(t reflect.Type) bool {
	n := t.NumOut()
	return n > 0 && t.Out(n-1).Implements(errorType)
}

// givesNothingBack reports whether a method has no answer of its own, a
// trailing error being the failure rather than an answer.
func givesNothingBack(t reflect.Type) bool {
	n := t.NumOut()
	if n > 0 && t.Out(n-1).Implements(errorType) {
		n--
	}
	return n == 0
}

// whatItWasCalledOn is the answer to a method that has none of its own.
//
// Such a method was called to do something rather than to say something, and
// what it did is to the thing it was called on. Handing back () says
// nothing at all and leaves the doing with nowhere to show; handing back the
// receiver, read afresh, is how a language whose values do not change says that
// something happened — as a new value, next to the old one, which still says
// what it always said.
//
// A handle is not read, so there is nothing to read again: it is the same
// handle, and giving it back is what lets one call follow another.
func whatItWasCalledOn(recv Value, target reflect.Value) Value {
	if _, held := AsOpaque(recv); held {
		return recv
	}
	return fromGo(target)
}

// callContext makes the context a call on a member is given, and the means of
// ending it.
func callContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), callTimeoutForBridge)
}

// CallMember calls a member of a value by name.
//
// What that means depends on what the value is: a method on something held
// from Go, a method on something read out of Go, or a field holding a function
// on a Meow object. A program writes the same thing either way, so the telling
// apart happens here rather than where it is written.
func CallMember(recv Value, name string, args ...Value) Value {
	switch v := recv.(type) {
	case *Opaque:
		if v.V == nil {
			return Defect("Hiss! Cannot call %s on nothing, nya~", name)
		}
		if name == "deref" && len(args) == 0 && isPlainPointer(reflect.TypeOf(v.V)) {
			if p := reflect.ValueOf(v.V); !p.IsNil() {
				return fromGo(p.Elem())
			}
		}
		ctx, cancel := callContext()
		return callMethodOn(ctx, cancel, v, v.V, v.String(), goMethodName(name), args)
	case *Kitty:
		if hasOut(args) {
			return Defect("Hiss! _ marks a Go out-parameter, so it only goes in a call to a Go function, nya~")
		}
		// Reading a member and calling one are the same question asked twice,
		// so they are answered in one place: a field holding a function is
		// called the same way either way.
		return Call(GetMember(v, name), args...)
	}
	// What was read out of Go is still the Go value it was read out of, so what
	// could be called on it there can be called on it here. Reading a url.URL
	// into a basket is what makes its fields reachable; it should not be what
	// makes its methods unreachable.
	if o, ok := recv.(Origin); ok && o.Origin() != nil {
		// A pointer to a plain number or text, read through, is read again by
		// asking it to be: it may have changed since, which a copy cannot say.
		if name == "deref" && len(args) == 0 {
			if p := reflect.ValueOf(o.Origin()); p.Kind() == reflect.Pointer && !p.IsNil() && p.Elem().Kind() != reflect.Struct {
				return fromGo(p.Elem())
			}
		}
		ctx, cancel := callContext()
		what := fmt.Sprintf("%T", o.Origin())
		return callMethodOn(ctx, cancel, recv, o.Origin(), what, goMethodName(name), args)
	}
	if _, nothing := recv.(*UnitValue); nothing && name == "deref" {
		return Defect("Hiss! Cannot deref nothing: the pointer is nil, nya~")
	}
	return Defect("Hiss! Cannot call %s on a %s, nya~", name, recv.Type())
}

// goMethodName spells a member the way Go writes a method name, so that a Meow
// program can say get_caller_identity for GetCallerIdentity. A name already in
// Go's spelling is left alone, which is how one this cannot reach is written.
func goMethodName(name string) string {
	if name == "" {
		return name
	}
	if r := name[0]; r >= 'A' && r <= 'Z' {
		return name
	}
	var b strings.Builder
	up := true
	for _, r := range name {
		if r == '_' {
			up = true
			continue
		}
		if up {
			b.WriteString(strings.ToUpper(string(r)))
			up = false
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// FromGo reads a Go value as a Meow one, holding whatever Meow has no shape
// for. It is what a Go package's own values — its constants, its variables —
// come across as.
func FromGo(v any) Value { return fromGo(reflect.ValueOf(v)) }

func callReflected(ctx context.Context, what string, fn reflect.Value, args []Value) Value {
	t := fn.Type()

	// A function that asks for a context is given one rather than being asked
	// for it in Meow, where there is nothing to pass.
	in := make([]reflect.Value, 0, t.NumIn())
	next := 0
	if t.NumIn() > 0 && t.In(0) == contextType {
		in = append(in, reflect.ValueOf(ctx))
		next = 1
	}

	wanted := t.NumIn() - next
	if t.IsVariadic() {
		if len(args) < wanted-1 {
			return Defect("Hiss! %s wants at least %d arguments, got %d, nya~", what, wanted-1, len(args))
		}
	} else if len(args) != wanted {
		return Defect("Hiss! %s wants %d arguments, got %d, nya~", what, wanted, len(args))
	}

	var targets []reflect.Value
	for i, arg := range args {
		pos := next + i
		var pt reflect.Type
		switch {
		case t.IsVariadic() && pos >= t.NumIn()-1:
			pt = t.In(t.NumIn() - 1).Elem()
		default:
			pt = t.In(pos)
		}
		if isOut(arg) {
			gv, target, ok := outTarget(pt)
			if !ok {
				return Defect("Hiss! %s argument %d: _ marks where a Go function writes its result, so the parameter has to be a pointer or any; this one is %s, nya~", what, i+1, pt)
			}
			in = append(in, gv)
			targets = append(targets, target)
			continue
		}
		gv, err := toGo(arg, pt)
		if err != nil {
			return Defect("Hiss! %s argument %d: %s, nya~", what, i+1, err)
		}
		in = append(in, gv)
	}

	return callAndRecover(what, fn, in, targets)
}

// callAndRecover makes the call. A function whose last result is an error
// answers a Result: Ok of what it returned, or Err of the text of the error. A panic is the
// library's failure: an Err for such a function, and a defect for any other.
//
// What is being called is someone else's code, reached by reflection. A
// library that panics, or an argument reflection will not take after all,
// would otherwise end the Meow program rather than be handled like any other
// failure. Only the program's own endings (a broken contract, a defect, a failed
// assertion, a scram) pass through: they are not the library's failure.
func callAndRecover(what string, fn reflect.Value, in, targets []reflect.Value) (v Value) {
	defer func() {
		if r := recover(); r != nil {
			// A Go library calling back into the program may be running a
			// function whose contract broke; that is the program's defect and
			// goes on to end it, not a failure of the library.
			switch r.(type) {
			case *Violation, AssertionFailure, ScramSignal:
				panic(r)
			}
			if returnsError(fn.Type()) {
				v = ErrOf("%s came apart: %v", what, r)
				return
			}
			v = Defect("Hiss! %s came apart: %v, nya~", what, r)
		}
	}()
	out := fn.Call(in)
	if len(targets) > 0 {
		return withOuts(what, fn.Type(), out, targets)
	}
	return resultOf(what, fn.Type(), out)
}

// resultOf turns what a Go function returned into one Meow value.
//
// A function whose last result is an error answers a Result: an Err of the text
// of that error when it is not nil, and otherwise an Ok of the rest (nothing at
// all, one value, or a tuple of them).
func resultOf(what string, t reflect.Type, out []reflect.Value) Value {
	if !returnsError(t) {
		return valuesOf(out)
	}
	last := out[len(out)-1]
	if !isNothing(last) {
		return ErrOf("%s", last.Interface().(error).Error())
	}
	return Ok(valuesOf(out[:len(out)-1]))
}

// valuesOf is what a Go function returned, as one Meow value.
func valuesOf(out []reflect.Value) Value {
	switch len(out) {
	case 0:
		return NewUnit()
	case 1:
		return fromGo(out[0])
	default:
		items := make([]Value, len(out))
		for i, o := range out {
			items[i] = fromGo(o)
		}
		return NewTuple(items...)
	}
}

// fromGo reads a Go value as a Meow one, keeping what it was read out of.
//
// Anything with no shape in Meow is carried whole rather than refused, which is
// what lets a client or a handle come back out of a call.
func fromGo(rv reflect.Value) Value { return fromGoWalk(rv, &walk{}) }

// maxReadDepth bounds how deep a Go value is read. What lies deeper is held
// rather than read: still callable, still passable on, just not opened up.
const maxReadDepth = 64

// maxReadNodes bounds how much of a Go value one reading takes in. A graph whose
// parts are shared without being cyclic fans out to as many reads as there are
// paths through it, which is exponential in its depth; past this, what is left
// is held, as with depth.
const maxReadNodes = 200000

// walk is where one reading of a Go value has been.
//
// Go values point back at themselves: a node holds its parent and its parent
// holds it, a syntax tree's identifier holds the object that holds the
// identifier. Reading every field of every pointer then never ends, and what
// ends instead is the whole program, by a stack overflow nothing can catch. So
// a record is read the first time it is met, and held when it is met again.
type walk struct {
	seen  map[uintptr]bool
	depth int
	nodes int
	// path is the maps and slices being read right now. A container that holds
	// itself — a map whose value is the map — is met again while it is open.
	path map[container]bool
}

// container identifies a map or slice by what it is made of, so that the same
// one met again is known for the same one.
type container struct {
	t reflect.Type
	p uintptr
	n int
}

// first reports whether a pointer has not been met in this reading yet, and
// notes it as met.
func (w *walk) first(p uintptr) bool {
	if w.seen == nil {
		w.seen = make(map[uintptr]bool)
	}
	if w.seen[p] {
		return false
	}
	w.seen[p] = true
	return true
}

func fromGoWalk(rv reflect.Value, w *walk) Value {
	w.depth++
	defer func() { w.depth-- }()
	if rv.IsValid() && rv.CanInterface() && !rv.Type().Implements(valueType) {
		switch rv.Kind() {
		case reflect.Pointer, reflect.Struct, reflect.Map, reflect.Slice, reflect.Array:
			w.nodes++
		}
	}
	if (w.depth > maxReadDepth || w.nodes > maxReadNodes) && rv.IsValid() && rv.CanInterface() && !rv.Type().Implements(valueType) {
		switch rv.Kind() {
		case reflect.Pointer, reflect.Struct, reflect.Map, reflect.Slice, reflect.Array, reflect.Interface:
			if !isNothing(rv) {
				return NewOpaque(rv.Type().String(), rv.Interface())
			}
		}
	}
	if k := rv.Kind(); (k == reflect.Map || k == reflect.Slice) && rv.IsValid() && rv.Len() > 0 && rv.CanInterface() &&
		!rv.Type().Implements(valueType) {
		key := container{t: rv.Type(), p: rv.Pointer(), n: rv.Len()}
		if w.path[key] {
			return NewOpaque(rv.Type().String(), rv.Interface())
		}
		if w.path == nil {
			w.path = make(map[container]bool)
		}
		w.path[key] = true
		defer delete(w.path, key)
	}
	v := readGo(rv, w)
	if worthKeeping(rv, v) {
		keep(v, rv.Interface())
	}
	return v
}

// worthKeeping reports whether the Go value a Meow one was read out of is worth
// keeping alongside what was read.
//
// A record always is. Its fields may not all be readable back — an interface
// field is a thing, not a shape — so having kept it is the only way to hand it
// on whole. Anything else is worth keeping when its Go type has methods, since
// then what was read is only part of what the value is. A plain string or a
// plain number is all there, and giving it an origin would say there is more to
// it than there is.
func worthKeeping(rv reflect.Value, v Value) bool {
	if !rv.IsValid() || !rv.CanInterface() {
		return false
	}
	// A Meow value that made the round trip was not read out of anything. It is
	// what it always was, and a basket a program wrote itself remembers nothing.
	if rv.Type().Implements(valueType) {
		return false
	}
	if _, isBasket := v.(*Map); isBasket {
		return true
	}
	// A pointer to a plain number or text is read through, and the pointer is
	// what is kept: a call that fills it in, as Parse fills what flag.String
	// gave, can then be read again, and handing it on hands on the pointer.
	if rv.Kind() == reflect.Pointer && !rv.IsNil() && rv.Elem().Kind() != reflect.Struct {
		return true
	}
	return rv.Type().NumMethod() > 0
}

// keep remembers the Go value a Meow one was read out of, for the kinds of
// value that can remember.
func keep(v Value, from any) {
	switch n := v.(type) {
	case *Int:
		n.from = from
	case *UInt:
		n.from = from
	case *Float:
		n.from = from
	case *String:
		n.from = from
	case *Bool:
		n.from = from
	case *List:
		n.from = from
	case *Map:
		n.from = from
	}
}

// readGo reads a Go value as a Meow one.
func readGo(rv reflect.Value, w *walk) Value {
	if !rv.IsValid() {
		return NewUnit()
	}
	// A Meow value that made the round trip is already what it should be.
	if rv.Type().Implements(valueType) {
		if isNothing(rv) {
			return NewUnit()
		}
		return rv.Interface().(Value)
	}
	switch rv.Kind() {
	case reflect.Interface:
		if rv.IsNil() {
			return NewUnit()
		}
		return fromGoWalk(rv.Elem(), w)
	case reflect.Pointer:
		if rv.IsNil() {
			return NewUnit()
		}
		// A handle is held rather than read, so what a constructor hands back
		// can be what the next call is made on.
		if isHandle(rv.Type()) {
			return NewOpaque(rv.Type().String(), rv.Interface())
		}
		// What is kept is the pointer, not the record it points at. A call
		// given the pointer back is then given the very one the program has,
		// so a call that changes something changes that.
		if el := rv.Elem(); el.Kind() == reflect.Struct && el.Type() != timeType {
			// Met again, a record is held rather than read again, which is what
			// stops a value that points back at itself from being read forever.
			if !w.first(rv.Pointer()) {
				return NewOpaque(rv.Type().String(), rv.Interface())
			}
			return structToMap(el, w)
		}
		// A pointer to a plain number or text is a pointer, not the number or
		// text: it is held, and .deref() reads what it points at now. A nil
		// one is () above, so a program can tell the two apart.
		//
		// A pointer to a plain kind that has methods of its own — a hash, a
		// counter — is state to call on, not a number to read: read, the calls
		// would land on a copy. It is held, so they land on the thing itself.
		if isPlainPointer(rv.Type()) || rv.Type().NumMethod() > 0 {
			return NewOpaque(rv.Type().String(), rv.Interface())
		}
		return fromGoWalk(rv.Elem(), w)
	case reflect.Bool:
		return NewBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return NewInt(rv.Int())
	case reflect.Uint8, reflect.Uint16, reflect.Uint32:
		return NewInt(int64(rv.Uint()))
	case reflect.Uint, reflect.Uint64, reflect.Uintptr:
		// These are 64 bits wide and may not fit an Int: they are a UInt,
		// whatever their value.
		return NewUInt(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return NewFloat(rv.Float())
	case reflect.String:
		return NewString(rv.String())
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return NewUnit()
		}
		// A run of bytes comes back as the text it spells, not as a list of
		// numbers: os.readFile gives the file's text, and a program that wants
		// the bytes of it can still ask for them as a litter of ints.
		if rv.Type().Elem().Kind() == reflect.Uint8 && rv.Kind() == reflect.Slice {
			return NewString(string(rv.Bytes()))
		}
		items := make([]Value, rv.Len())
		for i := range items {
			items[i] = fromGoWalk(rv.Index(i), w)
		}
		return NewList(items...)
	case reflect.Map:
		if rv.IsNil() {
			return NewUnit()
		}
		items := make(map[string]Value, rv.Len())
		for _, k := range rv.MapKeys() {
			items[fmt.Sprint(k.Interface())] = fromGoWalk(rv.MapIndex(k), w)
		}
		return NewMap(items)
	case reflect.Struct:
		if rv.Type() == timeType {
			return NewString(rv.Interface().(time.Time).Format(time.RFC3339))
		}
		// A record with nothing to read and something to call is a value that
		// keeps its state to itself — a decimal, an address. Read, it would be
		// an empty basket, every one equal to every other; held, it is itself.
		if heldWhole(rv.Type()) {
			return NewOpaque(opaqueName(rv), rv.Interface())
		}
		return structToMap(rv, w)
	}
	return NewOpaque(rv.Type().String(), rv.Interface())
}

// isNothing reports whether a value is a nil of a kind that can be one. Only
// some kinds can, and asking the others panics.
func isNothing(rv reflect.Value) bool {
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface,
		reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	}
	return false
}

// isHandle reports whether a pointer is something to call on rather than
// something to read.
//
// A client keeps its state to itself and answers by method; a record hands its
// fields over. Reading a client gives an empty basket and loses the very thing
// it was for, so what has nothing to read and something to call is held whole.
func isHandle(t reflect.Type) bool {
	if t.NumMethod() == 0 {
		return false
	}
	el := t.Elem()
	if el.Kind() != reflect.Struct {
		return false
	}
	for field := range el.Fields() {
		if field.IsExported() {
			return false
		}
	}
	return true
}

// heldWhole reports whether a record passed by value is something to call
// rather than something to read: no field of it can be seen, and it has methods.
func heldWhole(t reflect.Type) bool {
	if t.NumMethod() == 0 && reflect.PointerTo(t).NumMethod() == 0 {
		return false
	}
	for field := range t.Fields() {
		if field.IsExported() {
			return false
		}
	}
	return true
}

// opaqueName names a held record for a reader: its type, and what it says of
// itself when it can say.
func opaqueName(rv reflect.Value) string {
	if s, ok := rv.Interface().(fmt.Stringer); ok {
		return fmt.Sprintf("%s %s", rv.Type(), s.String())
	}
	return rv.Type().String()
}

// structToMap reads a record's exported fields as a basket, under the names a
// Meow program would write them with.
func structToMap(rv reflect.Value, w *walk) *Map {
	t := rv.Type()
	items := make(map[string]Value, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		items[snake(f.Name)] = fromGoWalk(rv.Field(i), w)
	}
	// What it came from is kept by fromGo, which is what a record read this way
	// is always reached through.
	return NewMap(items)
}

// toGo reads a Meow value as the Go type a call is asking for.
func toGo(v Value, t reflect.Type) (reflect.Value, error) {
	// Something being carried goes back exactly as it came.
	if o, ok := AsOpaque(v); ok {
		ov := reflect.ValueOf(o.V)
		if o.V != nil && ov.Type().AssignableTo(t) {
			return ov, nil
		}
		// A held pointer to a record or the like is read through where its
		// pointee is asked for. A pointer to a plain kind is not: it is a value
		// of its own, and only .deref() reads what it points at.
		plain := o.V != nil && isPlainPointer(ov.Type())
		if o.V != nil && !plain && ov.Kind() == reflect.Pointer && !ov.IsNil() && ov.Elem().Type().AssignableTo(t) {
			return ov.Elem(), nil
		}
		if plain {
			return reflect.Value{}, fmt.Errorf("cannot read %s as a %s; read what it points at with .deref()", o.String(), t)
		}
		return reflect.Value{}, fmt.Errorf("cannot read %s as a %s", o.String(), t)
	}
	// A function asking for a Meow value is handed it untouched.
	if t == valueType {
		return reflect.ValueOf(v), nil
	}
	if _, isNil := v.(*UnitValue); isNil {
		switch t.Kind() {
		case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map:
			return reflect.Zero(t), nil
		}
		return reflect.Value{}, fmt.Errorf("cannot read nothing as a %s", t)
	}
	// A basket read out of a Go record goes back as that record.
	if gv, ok := fromOrigin(v, t); ok {
		return gv, nil
	}
	if t.Kind() == reflect.Pointer {
		inner, err := toGo(v, t.Elem())
		if err != nil {
			return reflect.Value{}, err
		}
		p := reflect.New(t.Elem())
		p.Elem().Set(inner)
		return p, nil
	}

	switch t.Kind() {
	case reflect.Bool:
		// Only a bool is a bool. Reading the truthiness of anything else would
		// send "hairball" in as true and quietly turn a flag the wrong way.
		b, ok := v.(*Bool)
		if !ok {
			return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
		}
		return reflect.ValueOf(b.Val).Convert(t), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint8, reflect.Uint16, reflect.Uint32:
		if n, ok := v.(*Int); ok {
			return wholeNumber(n.Val, t)
		}
		return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
	case reflect.Uint, reflect.Uint64, reflect.Uintptr:
		// A UInt and nothing else: an Int does not go where a UInt is asked for.
		if n, ok := v.(*UInt); ok {
			return reflect.ValueOf(n.Val).Convert(t), nil
		}
		return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
	case reflect.Float32, reflect.Float64:
		switch n := v.(type) {
		case *Float:
			return reflect.ValueOf(n.Val).Convert(t), nil
		case *Int:
			return reflect.ValueOf(float64(n.Val)).Convert(t), nil
		}
		return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
	case reflect.String:
		s, ok := v.(*String)
		if !ok {
			return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
		}
		return reflect.ValueOf(s.Val).Convert(t), nil
	case reflect.Slice:
		// A String goes where Go wants a []byte: the bytes of the text, which is
		// what os.WriteFile and the writers of the standard library take.
		if s, isText := v.(*String); isText && t.Elem().Kind() == reflect.Uint8 {
			return reflect.ValueOf([]byte(s.Val)).Convert(t), nil
		}
		items, ok := elemsOf(v)
		if !ok {
			return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
		}
		out := reflect.MakeSlice(t, len(items), len(items))
		for i, item := range items {
			gv, err := toGo(item, t.Elem())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("element %d: %w", i+1, err)
			}
			out.Index(i).Set(gv)
		}
		return out, nil
	case reflect.Array:
		items, ok := elemsOf(v)
		if !ok {
			return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
		}
		if len(items) != t.Len() {
			noun := "list"
			if _, isTuple := v.(*Tuple); isTuple {
				noun = "tuple"
			}
			return reflect.Value{}, fmt.Errorf("cannot read a %s of %d as a %s", noun, len(items), t)
		}
		out := reflect.New(t).Elem()
		for i, item := range items {
			gv, err := toGo(item, t.Elem())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("element %d: %w", i+1, err)
			}
			out.Index(i).Set(gv)
		}
		return out, nil
	case reflect.Map:
		m, ok := v.(*Map)
		if !ok {
			return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
		}
		if t.Key().Kind() != reflect.String {
			return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", Word("basket"), t)
		}
		out := reflect.MakeMapWithSize(t, len(m.Items))
		for k, item := range m.Items {
			gv, err := toGo(item, t.Elem())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("%q: %w", k, err)
			}
			out.SetMapIndex(reflect.ValueOf(k).Convert(t.Key()), gv)
		}
		return out, nil
	case reflect.Interface:
		// An empty interface takes anything, and a great many Go functions ask
		// for one — Sprintf, Marshal. What goes in is the plain Go value
		// behind the Meow one.
		//
		// An interface with methods is another matter: only something held
		// from Go can satisfy one, which is settled above by whether it is
		// assignable.
		if t.NumMethod() > 0 {
			return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
		}
		plain, err := toAny(v)
		if err != nil {
			return reflect.Value{}, err
		}
		if plain == nil {
			return reflect.Zero(t), nil
		}
		return reflect.ValueOf(plain), nil
	case reflect.Struct:
		// A time went out as the text of it, so that is what comes back in.
		if t == timeType {
			s, ok := v.(*String)
			if !ok {
				return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
			}
			at, err := time.Parse(time.RFC3339, s.Val)
			if err != nil {
				return reflect.Value{}, fmt.Errorf("cannot read %q as a %s", s.Val, t)
			}
			return reflect.ValueOf(at), nil
		}
		return mapToStruct(v, t)
	}
	return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
}

// toAny reads a Meow value as the plain Go value behind it, which is what a
// call taking an empty interface is asking for.
//
// A list or a tuple becomes a []any, each element read the same way (so a tuple
// inside a list is a slice too), and a basket a map[string]any, which is the
// shape something like json.Marshal reads.
func toAny(v Value) (any, error) {
	// What was read out of Go is handed on as the Go value it was, not as the
	// plain shape it was read into: a key read out of a certificate is still a
	// key, and a url.URL marshals under Go's names for it. A pointer to a plain
	// number or text is the exception, read through rather than handed on, since
	// what is asked of a call taking anything is the thing and not the way to it.
	if o, ok := v.(Origin); ok && o.Origin() != nil {
		from := o.Origin()
		if rv := reflect.ValueOf(from); rv.Kind() == reflect.Pointer && rv.Elem().Kind() != reflect.Struct {
			if !rv.IsNil() {
				return rv.Elem().Interface(), nil
			}
		} else {
			return from, nil
		}
	}
	switch n := v.(type) {
	case *Opaque:
		return n.V, nil
	case *String:
		return n.Val, nil
	case *Int:
		return n.Val, nil
	case *UInt:
		return n.Val, nil
	case *Float:
		return n.Val, nil
	case *Bool:
		return n.Val, nil
	case *UnitValue:
		return nil, nil
	case *List:
		return anySlice(n.Items)
	case *Tuple:
		return anySlice(n.Elems)
	case *Map:
		out := make(map[string]any, len(n.Items))
		for k, item := range n.Items {
			each, err := toAny(item)
			if err != nil {
				return nil, fmt.Errorf("%q: %w", k, err)
			}
			out[k] = each
		}
		return out, nil
	}
	return nil, fmt.Errorf("cannot read a %s as a plain value", v.Type())
}

// elemsOf gives the elements of a list or a tuple, the two things that go where
// Go wants a slice or an array.
func elemsOf(v Value) ([]Value, bool) {
	switch n := v.(type) {
	case *List:
		return n.Items, true
	case *Tuple:
		return n.Elems, true
	}
	return nil, false
}

// anySlice reads the elements of a list or a tuple as a []any, each through
// toAny.
func anySlice(items []Value) ([]any, error) {
	out := make([]any, len(items))
	for i, item := range items {
		each, err := toAny(item)
		if err != nil {
			return nil, fmt.Errorf("element %d: %w", i+1, err)
		}
		out[i] = each
	}
	return out, nil
}

// fromOrigin gives back the Go value a Meow one was read out of, as the type
// the call is asking for, when the two are the same thing.
//
// A pointer kept and a pointer asked for is the very same pointer, which is
// what keeps a call that changes something working on the thing the program
// holds. The two crossings between a record and a pointer to one are what
// passing by value and taking an address already mean, so neither loses
// anything that was there.
//
// A value goes back as itself rather than as what it was read as. What it was
// read as answers "what does this look like in Meow", which is not the same
// question, and answering the wrong one loses whatever the reading did not say:
// a time.Time handed on is the time that was, down to the nanosecond, rather
// than what survives being written out as text and read back.
func fromOrigin(v Value, t reflect.Type) (reflect.Value, bool) {
	o, ok := v.(Origin)
	if !ok || o.Origin() == nil {
		return reflect.Value{}, false
	}
	from := reflect.ValueOf(o.Origin())
	switch {
	case from.Type() == t:
		return from, true
	// Only something from Go can satisfy an interface with methods, and what
	// was read out of Go is something from Go. An empty interface is not this
	// case: it asks for the plain value behind the Meow one, which is what a
	// call like json.Marshal is reading for.
	case t.Kind() == reflect.Interface && t.NumMethod() > 0 && from.Type().AssignableTo(t):
		return from, true
	case t.Kind() == reflect.Pointer && from.Type() == t.Elem():
		p := reflect.New(t.Elem())
		p.Elem().Set(from)
		return p, true
	case from.Kind() == reflect.Pointer && !from.IsNil() && from.Type().Elem() == t:
		return from.Elem(), true
	}
	return reflect.Value{}, false
}

// wholeNumber writes a number as the sized Go integer a call asks for, saying
// so when it would not fit rather than letting it wrap around into a different
// number.
func wholeNumber(n int64, t reflect.Type) (reflect.Value, error) {
	out := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if out.OverflowInt(n) {
			return reflect.Value{}, fmt.Errorf("%d does not fit in a %s", n, t)
		}
		out.SetInt(n)
	default:
		if n < 0 || out.OverflowUint(uint64(n)) {
			return reflect.Value{}, fmt.Errorf("%d does not fit in a %s", n, t)
		}
		out.SetUint(uint64(n))
	}
	return out, nil
}

// mapToStruct fills a record's exported fields from a basket, by the names a
// Meow program writes. A field the basket does not mention is left as it is.
func mapToStruct(v Value, t reflect.Type) (reflect.Value, error) {
	m, ok := v.(*Map)
	if !ok {
		return reflect.Value{}, fmt.Errorf("cannot read a %s as a %s", v.Type(), t)
	}
	out := reflect.New(t).Elem()
	fields := make(map[string]int, t.NumField())
	for i := range t.NumField() {
		if f := t.Field(i); f.IsExported() {
			fields[snake(f.Name)] = i
			// The name a field used to be given is still understood on the way in,
			// so a program written before the plural was kept whole goes on working.
			if old := snakeBefore(f.Name); old != snake(f.Name) {
				if _, taken := fields[old]; !taken {
					fields[old] = i
				}
			}
		}
	}
	for k, item := range m.Items {
		i, known := fields[k]
		if !known {
			return reflect.Value{}, fmt.Errorf("%s has no %q", t, k)
		}
		gv, err := toGo(item, t.Field(i).Type)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("%q: %w", k, err)
		}
		out.Field(i).Set(gv)
	}
	return out, nil
}

// snake writes a Go field name the way a Meow program reads it: UserId becomes
// user_id, ARN becomes arn.
func snake(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		upper := r >= 'A' && r <= 'Z'
		if upper && i > 0 {
			prev := runes[i-1]
			prevLower := (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')
			nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
			// A plural "s" closing a run of capitals — URIs, RootCAs, PolicyARNs —
			// belongs to the word before it rather than starting one of its own.
			if nextLower && !prevLower && runes[i+1] == 's' && (i+2 == len(runes) || (runes[i+2] >= 'A' && runes[i+2] <= 'Z')) {
				nextLower = false
			}
			if prevLower || nextLower {
				b.WriteByte('_')
			}
		}
		if upper {
			b.WriteRune(r - 'A' + 'a')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// snakeBefore is snake as it was before a plural "s" after capitals was kept
// with its word: URIs was ur_is.
func snakeBefore(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		upper := r >= 'A' && r <= 'Z'
		if upper && i > 0 {
			prev := runes[i-1]
			prevLower := (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')
			nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
			if prevLower || nextLower {
				b.WriteByte('_')
			}
		}
		if upper {
			b.WriteRune(r - 'A' + 'a')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// GetMember reads a member of a value without calling it.
//
// A field of a Meow object is what it holds. A member that is a method of something
// from Go is that method
// bound to what it was reached through, which is a function in its own right.
// It can be piped into, handed to lick, or kept for later like any other.
//
// That is what a language of values has instead of a chain of calls:
// new_replacer gives a thing, .replace on it gives a function, and
// "aaa" |=| that gives the answer, left to right, with nothing needing to
// follow a closing bracket.
//
// A member that is not there fails here rather than when the function it would
// have been is called, so the failure names the place it was written.
func GetMember(recv Value, name string) Value {
	if k, isKitty := recv.(*Kitty); isKitty {
		if held, has := k.Fields[name]; has {
			return held
		}
		return k.GetField(name)
	}
	target, what, fromGo := goBehind(recv)
	if !fromGo {
		return Defect("Hiss! Cannot read %s of a %s, nya~", name, recv.Type())
	}
	// A record read from Go is a basket of its fields, under the names a
	// program writes (status_code), and a field is reached with a dot as well:
	// by that name, or by the spelling Go gives it (StatusCode). Only a struct
	// is a record: a map from Go that has methods (url.Values) holds keys the
	// program chose, and a key named like a method does not hide it. A method
	// the name spells exactly is the method even when a field has the same name
	// in lower case (a field OK beside a method Ok); the field is then reached
	// with brackets.
	if m, isMap := recv.(*Map); isMap && isStruct(target) {
		if _, _, isMethod := methodOf(target, goMethodName(name)); !isMethod {
			if field, has := m.Get(name); has {
				return field
			}
			if field, has := m.Get(snake(name)); has {
				return field
			}
		}
	}
	if method := goMethodName(name); !isDeref(recv, name) {
		if _, _, found := methodOf(target, method); !found {
			return Defect("Hiss! %s has no %s, nya~", what, method)
		}
	}
	return NewFunc(name, func(args ...Value) Value {
		return CallMember(recv, name, args...)
	})
}

// isPlainPointer reports whether t is a pointer to a bool, a number or text:
// what the checker types as a pointer, read again with deref.
func isPlainPointer(t reflect.Type) bool {
	if t == nil || t.Kind() != reflect.Pointer {
		return false
	}
	switch t.Elem().Kind() {
	case reflect.Bool, reflect.String, reflect.Float32, reflect.Float64,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	}
	return false
}

// isStruct reports whether v, a Go value, is a struct or a pointer to one.
func isStruct(v any) bool {
	t := reflect.TypeOf(v)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t != nil && t.Kind() == reflect.Struct
}

// isDeref reports whether a member is deref asked of a pointer to a plain
// number or text, which CallMember answers by reading the pointer again.
func isDeref(recv Value, name string) bool {
	if op, held := AsOpaque(recv); held && name == "deref" {
		return op.V != nil && isPlainPointer(reflect.TypeOf(op.V))
	}
	o, ok := recv.(Origin)
	if name != "deref" || !ok || o.Origin() == nil {
		return false
	}
	p := reflect.ValueOf(o.Origin())
	return p.Kind() == reflect.Pointer && !p.IsNil() && p.Elem().Kind() != reflect.Struct
}

// goBehind is the Go value a Meow one is held as or was read out of, named the
// way anything going wrong should name it.
func goBehind(v Value) (target any, what string, fromGo bool) {
	if o, held := AsOpaque(v); held {
		if o.V == nil {
			return nil, "", false
		}
		return o.V, o.String(), true
	}
	if o, ok := v.(Origin); ok && o.Origin() != nil {
		return o.Origin(), fmt.Sprintf("%T", o.Origin()), true
	}
	return nil, "", false
}

// ConvertTo converts a Meow value to the Go type T, which a program writes as a
// call: time.Duration(5). what is the type as the program wrote it, for what is
// said when the value is not one T can be.
//
// The conversion is the one a call into Go makes of an argument, so the same
// values go: a whole number to an integer type, held to its range, and a UInt
// to an unsigned 64-bit one. What comes back is read as any value from Go is,
// and kept as the Go value it is, which is what gives it the type's methods.
func ConvertTo[T any](what string, v Value) Value {
	return Convert(what, v, reflect.TypeFor[T]())
}

// Convert is ConvertTo for a type known only at run time.
func Convert(what string, v Value, t reflect.Type) Value {
	gv, err := toGo(v, t)
	if err != nil {
		return Defect("Hiss! %s: %v, nya~", what, err)
	}
	return fromGo(gv)
}
