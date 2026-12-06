package meowrt

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Decoders, in the way Elm has them: a Decoder says which parts of a value of
// no known type to read, and as what. Nothing here reads anything until Decode
// applies one to a value, and every decoder is pure: it builds a new value and
// leaves the one it was given as it was.
//
// A failure is a string that says where it happened and what was wanted:
//
//	at .users[2].age: expected Int, found String
//
// The place is the path from the value decoded, `.name` for a field and `[i]`
// for a list element counted from 0, and `the top` for the value itself.

// Decoder is a value that reads another value. run takes the value and the
// path to it, and answers what it read, or a failure message that is not
// empty; the message already has the path in it.
type Decoder struct {
	run func(v Value, path string) (Value, string)
}

func (d *Decoder) Type() string   { return "Decoder" }
func (d *Decoder) String() string { return "<" + Word("palate") + ">" }
func (d *Decoder) IsTruthy() bool { return true }

// failure is the message for a value that is not what a decoder wanted.
func failure(path, msg string) string {
	if path == "" {
		path = "the top"
	}
	return "at " + path + ": " + msg
}

// foundName is how a message names the type of a value it found: JSON's null
// is null, and the rest are written in the program's dialect's words.
func foundName(v Value) string {
	switch v := v.(type) {
	case nil, *UnitValue:
		return "null"
	case *Int:
		return Word("int")
	case *Float:
		return Word("float")
	case *String:
		return Word("string")
	case *Bool:
		return Word("bool")
	case *List:
		return Word("litter")
	case *Map:
		return Word("basket")
	default:
		return v.Type()
	}
}

func expected(path, want string, v Value) string {
	return failure(path, "expected "+want+", found "+foundName(v))
}

// The decoders of the four scalar types.
var (
	TasteInt Value = &Decoder{run: func(v Value, path string) (Value, string) {
		switch x := v.(type) {
		case *Int:
			return NewInt(x.Val), ""
		case *Float:
			// A float is an int when it holds a whole number that an int can:
			// JSON reads every number as a float.
			if x.Val == math.Trunc(x.Val) && x.Val >= -(1<<63) && x.Val < 1<<63 {
				return NewInt(int64(x.Val)), ""
			}
		}
		return nil, expected(path, Word("int"), v)
	}}
	TasteFloat Value = &Decoder{run: func(v Value, path string) (Value, string) {
		switch x := v.(type) {
		case *Int:
			return NewFloat(float64(x.Val)), ""
		case *Float:
			return NewFloat(x.Val), ""
		}
		return nil, expected(path, Word("float"), v)
	}}
	TasteString Value = &Decoder{run: func(v Value, path string) (Value, string) {
		if x, ok := v.(*String); ok {
			return NewString(x.Val), ""
		}
		return nil, expected(path, Word("string"), v)
	}}
	TasteBool Value = &Decoder{run: func(v Value, path string) (Value, string) {
		if x, ok := v.(*Bool); ok {
			return NewBool(x.Val), ""
		}
		return nil, expected(path, Word("bool"), v)
	}}
)

// elemPath is the path to the i-th element of a list at path.
func elemPath(path string, i int) string { return path + "[" + strconv.Itoa(i) + "]" }

// fieldPath is the path to the field of a basket at path.
func fieldPath(path, name string) string { return path + "." + name }

// TasteLitter (taste_litter) reads a list, each element with d.
func TasteLitter(d Value) Value {
	elem := asDecoder("taste_litter", d)
	return &Decoder{run: func(v Value, path string) (Value, string) {
		l, ok := v.(*List)
		if !ok {
			return nil, expected(path, Word("litter"), v)
		}
		out := make([]Value, len(l.Items))
		for i, item := range l.Items {
			got, msg := elem.run(item, elemPath(path, i))
			if msg != "" {
				return nil, msg
			}
			out[i] = got
		}
		return NewList(out...), ""
	}}
}

// TasteBasket (taste_basket) reads a basket, each value with d. The keys are
// visited in sorted order, so the failure reported is the same every run.
func TasteBasket(d Value) Value {
	elem := asDecoder("taste_basket", d)
	return &Decoder{run: func(v Value, path string) (Value, string) {
		m, ok := v.(*Map)
		if !ok {
			return nil, expected(path, Word("basket"), v)
		}
		out := make(map[string]Value, len(m.Items))
		for _, k := range slices.Sorted(maps.Keys(m.Items)) {
			got, msg := elem.run(m.Items[k], fieldPath(path, k))
			if msg != "" {
				return nil, msg
			}
			out[k] = got
		}
		return NewMap(out), ""
	}}
}

// fieldName reads the name a field decoder was given.
func fieldName(builtin string, name Value) string {
	s, f := TryAsString(name)
	if f != nil {
		Defect("Hiss! %s needs a string for the field name, got %s, nya~", Word(builtin), typeNameOf(name))
	}
	return s
}

// SniffOut (sniff_out) reads the field of a basket called name, with d. A
// field that is not there is a failure.
func SniffOut(name, d Value) Value {
	key := fieldName("sniff_out", name)
	inner := asDecoder("sniff_out", d)
	return &Decoder{run: func(v Value, path string) (Value, string) {
		m, ok := v.(*Map)
		if !ok {
			return nil, expected(path, Word("basket"), v)
		}
		item, found := m.Get(key)
		if !found {
			return nil, failure(fieldPath(path, key), "missing field")
		}
		return inner.run(item, fieldPath(path, key))
	}}
}

// SniffMaybe (sniff_maybe) reads the field of a basket called name, with d, as
// an Option: None when the field is not there or is null, Some of what d read
// when it is. A field that is there and is not what d wanted is a failure.
func SniffMaybe(name, d Value) Value {
	key := fieldName("sniff_maybe", name)
	inner := asDecoder("sniff_maybe", d)
	return &Decoder{run: func(v Value, path string) (Value, string) {
		m, ok := v.(*Map)
		if !ok {
			return nil, expected(path, Word("basket"), v)
		}
		item, found := m.Get(key)
		if !found || isNull(item) {
			return None(), ""
		}
		got, msg := inner.run(item, fieldPath(path, key))
		if msg != "" {
			return nil, msg
		}
		return Some(got), ""
	}}
}

// isNull reports whether v is what a JSON null or a Go nil arrives as.
func isNull(v Value) bool {
	switch v.(type) {
	case nil, *UnitValue:
		return true
	}
	return false
}

// mapN is TasteMap and TasteMap2..8: every decoder reads the same value, in
// order, and the function is called on what they read. The leftmost failure is
// the one reported.
func mapN(builtin string, f Value, ds ...Value) Value {
	decs := make([]*Decoder, len(ds))
	for i, d := range ds {
		decs[i] = asDecoder(builtin, d)
	}
	return &Decoder{run: func(v Value, path string) (Value, string) {
		got := make([]Value, len(decs))
		for i, d := range decs {
			x, msg := d.run(v, path)
			if msg != "" {
				return nil, msg
			}
			got[i] = x
		}
		return Call(f, got...), ""
	}}
}

// TasteMap (taste_map) is a decoder that reads with d and gives what f makes of
// it.
func TasteMap(f, d Value) Value { return mapN("taste_map", f, d) }

// TasteMap2 to TasteMap8 (taste_map2 .. taste_map8) read the one value with
// each decoder and give what f makes of everything read, in that order.
func TasteMap2(f, a, b Value) Value { return mapN("taste_map2", f, a, b) }
func TasteMap3(f, a, b, c Value) Value {
	return mapN("taste_map3", f, a, b, c)
}
func TasteMap4(f, a, b, c, d Value) Value {
	return mapN("taste_map4", f, a, b, c, d)
}
func TasteMap5(f, a, b, c, d, e Value) Value {
	return mapN("taste_map5", f, a, b, c, d, e)
}
func TasteMap6(f, a, b, c, d, e, g Value) Value {
	return mapN("taste_map6", f, a, b, c, d, e, g)
}
func TasteMap7(f, a, b, c, d, e, g, h Value) Value {
	return mapN("taste_map7", f, a, b, c, d, e, g, h)
}
func TasteMap8(f, a, b, c, d, e, g, h, i Value) Value {
	return mapN("taste_map8", f, a, b, c, d, e, g, h, i)
}

// TasteThen (taste_then) reads with d, then reads the same value, at the same
// path, with the decoder f makes of what d read. A function that makes
// anything else is a defect.
func TasteThen(f, d Value) Value {
	first := asDecoder("taste_then", d)
	return &Decoder{run: func(v Value, path string) (Value, string) {
		x, msg := first.run(v, path)
		if msg != "" {
			return nil, msg
		}
		next, ok := Call(f, x).(*Decoder)
		if !ok {
			Defect("Hiss! %s needs a function that makes a %s, nya~", Word("taste_then"), Word("palate"))
		}
		return next.run(v, path)
	}}
}

// TasteServe (taste_serve) is a decoder that reads nothing and gives x.
func TasteServe(x Value) Value {
	return &Decoder{run: func(Value, string) (Value, string) { return x, "" }}
}

// TasteSpit (taste_spit) is a decoder that always fails, with msg and where it
// failed.
func TasteSpit(msg Value) Value {
	text, f := TryAsString(msg)
	if f != nil {
		Defect("Hiss! %s needs a string for the message, got %s, nya~", Word("taste_spit"), typeNameOf(msg))
	}
	return &Decoder{run: func(_ Value, path string) (Value, string) { return nil, failure(path, text) }}
}

// TasteAny (taste_any) reads with the first decoder of the list that can. When
// none can, the failure lists what each said.
func TasteAny(list Value) Value {
	l, f := TryAsList(list)
	if f != nil {
		Defect("Hiss! %s needs a %s of decoders, got %s, nya~", Word("taste_any"), Word("litter"), typeNameOf(list))
	}
	decs := make([]*Decoder, len(l.Items))
	for i, d := range l.Items {
		decs[i] = asDecoder("taste_any", d)
	}
	return &Decoder{run: func(v Value, path string) (Value, string) {
		msgs := make([]string, len(decs))
		for i, d := range decs {
			x, msg := d.run(v, path)
			if msg == "" {
				return x, ""
			}
			msgs[i] = "(" + strconv.Itoa(i+1) + ") " + msg
		}
		out := "none of " + strconv.Itoa(len(decs)) + " decoders matched"
		if len(msgs) > 0 {
			out += ": " + strings.Join(msgs, "; ")
		}
		return nil, out
	}}
}

// asDecoder reads what a builtin was given as a decoder; anything else is a
// defect, the same as any builtin handed the wrong kind of value.
func asDecoder(builtin string, v Value) *Decoder {
	if d, ok := v.(*Decoder); ok {
		return d
	}
	Defect("Hiss! %s needs a %s, got %s, nya~", Word(builtin), Word("palate"), typeNameOf(v))
	return nil
}

// Decode (taste) applies a decoder to a value: Ok of what it read, or Err of
// the message that says where the value was not what the decoder wanted.
func Decode(d, v Value) Value {
	got, msg := asDecoder("taste", d).run(v, "")
	if msg != "" {
		return Err(NewString(msg))
	}
	return Ok(got)
}
