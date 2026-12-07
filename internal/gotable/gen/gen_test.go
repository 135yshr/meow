package main

import (
	"go/build"
	"os"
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
		`"toUpper"`, // unexported
		`"Builder"`, // a struct type: nothing it is read as
		// These block the one thread the playground has.
		`"Sleep"`, `"After"`, `"Tick"`, `"NewTimer"`, `"NewTicker"`, `"AfterFunc"`,
	} {
		if strings.Contains(src, unwanted) {
			t.Errorf("table holds %s", unwanted)
		}
	}
}

// An untyped constant past the largest int but within a uint64 is a UInt, so
// it is held as a uint64; one that fits an int is held as before.
func TestGenerateHoldsABigConstantAsAUint64(t *testing.T) {
	src := generate(t, "math")
	for _, want := range []string{
		`"MaxUint64":`, `reflect.ValueOf(uint64(p_math.MaxUint64))`,
		`"MaxInt64":`, `reflect.ValueOf(p_math.MaxInt64)`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("table lacks %s", want)
		}
	}
}

// The table is the same on every host: math.MaxUint is 2^32-1 on a 32-bit one,
// where it would be left an int, but the playground is 64-bit and reads it as
// a uint64 there.
func TestGenerateDoesNotDependOnTheHostsWordSize(t *testing.T) {
	old := build.Default.GOARCH
	build.Default.GOARCH = "386"
	defer func() { build.Default.GOARCH = old }()
	src := generate(t, "math")
	if !strings.Contains(src, `reflect.ValueOf(uint64(p_math.MaxUint))`) {
		t.Errorf("MaxUint is not converted to a uint64 on a 32-bit host:\n%s", src)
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

// The playground reaches these eight Go packages and no others. (Starts green:
// the list was written with the generator.)
func TestPackagesAreTheAgreedEight(t *testing.T) {
	want := []string{
		"encoding/json", "math", "regexp", "strconv",
		"strings", "time", "unicode", "unicode/utf8",
	}
	if strings.Join(packages, " ") != strings.Join(want, " ") {
		t.Errorf("packages = %v, want %v", packages, want)
	}
}

// table_gen.go is what Generate writes, to the byte: a change to the package
// list or the rules that leaves it behind fails here, and `go generate` mends it.
func TestCommittedTableIsUpToDate(t *testing.T) {
	want, err := Generate(packages)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../table_gen.go")
	if err != nil {
		t.Fatalf("no committed table: %v", err)
	}
	if string(got) != string(want) {
		t.Error("table_gen.go is out of date: run `go generate ./internal/gotable`")
	}
}

// A type a program converts to by calling it is held, as its reflect.Type: one
// that is read as a number, text, a list or a basket, and nothing else.
func TestGenerateHoldsTheTypesAProgramConvertsTo(t *testing.T) {
	src := strings.Join(strings.Fields(generate(t, "time", "strings", "sync")), " ")
	for _, want := range []string{
		`"Duration": reflect.ValueOf(reflect.TypeFor[p_time.Duration]())`,
		`"Month": reflect.ValueOf(reflect.TypeFor[p_time.Month]())`,
		`"Time": reflect.ValueOf(reflect.TypeFor[p_time.Time]())`, // read as text
	} {
		if !strings.Contains(src, want) {
			t.Errorf("table lacks %s", want)
		}
	}
	for _, unwanted := range []string{
		`"Location"`, // a struct
		`"Builder"`,  // a struct
		`"Mutex"`,    // a struct
		`"Timer"`,    // a struct
	} {
		if strings.Contains(src, unwanted) {
			t.Errorf("table holds %s", unwanted)
		}
	}
}
