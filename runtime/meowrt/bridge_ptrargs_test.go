package meowrt

import (
	"reflect"
	"strings"
	"testing"
)

// A held pointer to a plain kind is not read as its pointee where a scalar is
// asked for: it is .deref() that reads it.
func TestToGoDoesNotUnwrapAHeldPlainPointer(t *testing.T) {
	n := 7
	_, err := toGo(NewOpaque("*int", &n), reflect.TypeOf(0))
	if err == nil || !strings.Contains(err.Error(), ".deref()") {
		t.Errorf("got %v, want an error naming .deref()", err)
	}
	got, err := toGo(NewOpaque("*int", &n), reflect.TypeOf(&n))
	if err != nil || got.Interface().(*int) != &n {
		t.Errorf("a pointer parameter must take the held pointer, got %v, %v", got, err)
	}
}

// A held pointer that is not to a plain kind keeps being read through.
func TestToGoStillUnwrapsOtherHeldPointers(t *testing.T) {
	type rec struct{ A int }
	r := &rec{A: 1}
	got, err := toGo(NewOpaque("*rec", r), reflect.TypeOf(rec{}))
	if err != nil || got.Interface().(rec).A != 1 {
		t.Errorf("got %v, %v", got, err)
	}
}
