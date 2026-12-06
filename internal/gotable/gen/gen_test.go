package main

import (
	"strings"
	"testing"
)

func generate(t *testing.T, paths ...string) string {
	t.Helper()
	src, err := Generate(paths)
	if err != nil {
		t.Fatalf("Generate(%v): %v", paths, err)
	}
	return string(src)
}

// What the table holds is what a program may name: exported functions,
// constants and variables, and nothing the bridge cannot use.
func TestGenerateKeepsOnlyWhatCanBeCalled(t *testing.T) {
	src := generate(t, "strings", "math", "time")
	for _, want := range []string{
		`"ToUpper":`, // a function
		`"Pi":`,      // an untyped constant
		`"Second":`,  // a typed constant
		`"UTC":`,     // a variable
		`"strings": {`, `"math": {`, `"time": {`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("table lacks %s", want)
		}
	}
	for _, unwanted := range []string{
		`"toUpper"`,   // unexported
		`"Builder"`,   // a type name
		`"MaxUint64"`, // fits no int
		// These block the one thread the playground has.
		`"Sleep"`, `"After"`, `"Tick"`, `"NewTimer"`, `"NewTicker"`, `"AfterFunc"`,
	} {
		if strings.Contains(src, unwanted) {
			t.Errorf("table holds %s", unwanted)
		}
	}
}

func TestGenerateLeavesOutGenericFunctions(t *testing.T) {
	src := generate(t, "slices")
	if strings.Contains(src, `"Sort"`) || strings.Contains(src, `"Contains"`) {
		t.Errorf("table holds a generic function:\n%s", src)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	a := generate(t, "strings", "math", "unicode/utf8")
	b := generate(t, "unicode/utf8", "math", "strings")
	if a != b {
		t.Error("the same packages in another order give another table")
	}
}
