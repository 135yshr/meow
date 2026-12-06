package gotable

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestTableHoldsValues(t *testing.T) {
	if len(Packages) == 0 {
		t.Fatal("the table is empty")
	}
	if v := Packages["strings"]["ToUpper"]; v.Kind() != reflect.Func {
		t.Errorf("strings.ToUpper is a %v, want a func", v.Kind())
	}
	if v := Packages["math"]["Pi"]; v.Kind() != reflect.Float64 {
		t.Errorf("math.Pi is a %v, want a float64", v.Kind())
	}
	if v := Packages["time"]["Second"]; v.Type() != reflect.TypeOf(time.Duration(0)) {
		t.Errorf("time.Second is a %v, want a time.Duration", v.Type())
	}
}

// The compiler and the CLIs never link the table or the interpreter: the
// packages in it are for the playground alone. (Starts green: nothing imports
// it yet; this keeps it so.)
func TestCommandLineToolsDoNotLinkTheTable(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "../../cmd/meow", "../../cmd/whisker").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, banned := range []string{"/internal/gotable", "/pkg/interpreter"} {
		for _, dep := range strings.Fields(string(out)) {
			if strings.HasSuffix(dep, banned) {
				t.Errorf("the command line tools depend on %s", dep)
			}
		}
	}
}
