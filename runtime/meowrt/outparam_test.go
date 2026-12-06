package meowrt_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

// counter is something a call writes into through a method.
type counter struct{ n int }

func (c *counter) Load(dst *int) { *dst = c.n }

func (c *counter) LoadChecked(dst *int) error {
	if c.n < 0 {
		return errors.New("negative")
	}
	*dst = c.n
	return nil
}

func TestOutParamPointer(t *testing.T) {
	write := func(dst *int, n int) { *dst = n }
	writeErr := func(dst *int, n int) error {
		if n < 0 {
			return errors.New("negative")
		}
		*dst = n
		return nil
	}
	writeBoth := func(dst *int, n int) (string, error) {
		*dst = n
		return fmt.Sprint("wrote ", n), nil
	}
	writeOwn := func(dst *int) string { *dst = 4; return "own" }
	twoOuts := func(a *int, b *string) { *a = 1; *b = "two" }

	tests := []struct {
		name string
		fn   any
		args []meowrt.Value
		want string
	}{
		{"nothing else comes back", write, []meowrt.Value{meowrt.Out(), meowrt.NewInt(7)}, "7"},
		{"only an error is a result of the value", writeErr, []meowrt.Value{meowrt.Out(), meowrt.NewInt(7)}, "Ok(7)"},
		{"the error is the failure", writeErr, []meowrt.Value{meowrt.Out(), meowrt.NewInt(-1)}, "Err(negative)"},
		{"results of its own after the value", writeOwn, []meowrt.Value{meowrt.Out()}, "(4, own)"},
		{"results of its own and an error", writeBoth, []meowrt.Value{meowrt.Out(), meowrt.NewInt(3)}, "Ok((3, wrote 3))"},
		{"more than one in argument order", twoOuts, []meowrt.Value{meowrt.Out(), meowrt.Out()}, "(1, two)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := meowrt.CallGo(tt.name, tt.fn, tt.args...); got.String() != tt.want {
				t.Errorf("got %q, want %q", got.String(), tt.want)
			}
		})
	}
}

func TestOutParamAny(t *testing.T) {
	unmarshal := func(text string) meowrt.Value {
		return meowrt.CallGo("json.unmarshal", json.Unmarshal, meowrt.NewString(text), meowrt.Out())
	}
	// A JSON object is a basket, an array a litter, and numbers are floats.
	obj := okValue(t, unmarshal(`{"name": "Tama", "age": 3, "tags": ["a", "b"], "owner": {"id": 1.5}, "x": null, "ok": true}`))
	m, isMap := obj.(*meowrt.Map)
	if !isMap {
		t.Fatalf("got %T, want a basket", obj)
	}
	if got := m.Items["name"].String(); got != "Tama" {
		t.Errorf("name: %s", got)
	}
	if f, isFloat := m.Items["age"].(*meowrt.Float); !isFloat || f.Val != 3 {
		t.Errorf("age: %v", m.Items["age"])
	}
	if l, isList := m.Items["tags"].(*meowrt.List); !isList || len(l.Items) != 2 || l.Items[1].String() != "b" {
		t.Errorf("tags: %v", m.Items["tags"])
	}
	if o, isMap := m.Items["owner"].(*meowrt.Map); !isMap || o.Items["id"].String() != "1.5" {
		t.Errorf("owner: %v", m.Items["owner"])
	}
	if _, isUnit := m.Items["x"].(*meowrt.UnitValue); !isUnit {
		t.Errorf("x: %v", m.Items["x"])
	}
	if b, isBool := m.Items["ok"].(*meowrt.Bool); !isBool || !b.Val {
		t.Errorf("ok: %v", m.Items["ok"])
	}

	arr := okValue(t, unmarshal(`[1, "two", [3]]`))
	if l, isList := arr.(*meowrt.List); !isList || len(l.Items) != 3 {
		t.Errorf("array: %v", arr)
	}
	for text, want := range map[string]string{`"hi"`: "hi", `2.5`: "2.5", `true`: "true", `null`: "()"} {
		if got := okValue(t, unmarshal(text)); got.String() != want {
			t.Errorf("%s: got %s, want %s", text, got, want)
		}
	}

	// Go's own message is the Err.
	bad := unmarshal(`{"name": `)
	if !meowrt.IsErr(bad) || !strings.Contains(bad.String(), "unexpected end of JSON input") {
		t.Errorf("got %s", bad)
	}
}

func TestOutParamOnAMember(t *testing.T) {
	c := meowrt.NewOpaque("counter", &counter{n: 5})
	if got := meowrt.CallMember(c, "load", meowrt.Out()); got.String() != "5" {
		t.Errorf("load: got %s", got)
	}
	if got := meowrt.CallMember(c, "load_checked", meowrt.Out()); got.String() != "Ok(5)" {
		t.Errorf("load_checked: got %s", got)
	}
	bad := meowrt.NewOpaque("counter", &counter{n: -1})
	if got := meowrt.CallMember(bad, "load_checked", meowrt.Out()); got.String() != "Err(negative)" {
		t.Errorf("load_checked: got %s", got)
	}
}

func TestOutParamNeedsAPointerOrAny(t *testing.T) {
	for _, tt := range []struct {
		fn   any
		want string
	}{
		{func(n int) {}, "_ marks where a Go function writes its result, so the parameter has to be a pointer or any; this one is int"},
		{func(r fmt.Stringer) {}, "this one is fmt.Stringer"},
	} {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("want a defect containing %q", tt.want)
				}
				if got := fmt.Sprint(r); !strings.Contains(got, tt.want) {
					t.Errorf("got %q, want it to contain %q", got, tt.want)
				}
			}()
			meowrt.CallGo("f", tt.fn, meowrt.Out())
		}()
	}
}

// okValue is what an Ok holds.
func okValue(t *testing.T, v meowrt.Value) meowrt.Value {
	t.Helper()
	if meowrt.IsErr(v) {
		t.Fatalf("got %s, want an Ok", v)
	}
	return meowrt.TryValue(v)
}
