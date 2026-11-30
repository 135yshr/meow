package compiler_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

func compileWhisker(source string) error {
	c := compiler.New(nil)
	c.SetDialect(dialect.Whisker)
	_, err := c.CompileToGo(source, "prog.wsk")
	return err
}

func TestANewTypeIsNotTheTypeItWraps(t *testing.T) {
	err := compileWhisker("type Age int\nfn years(n int) int { return n }\nlet a = Age(3)\nyears(a)\n")
	if err == nil {
		t.Fatal("passing an Age where an int is wanted compiled, want a type error")
	}
}

func TestAnAliasIsTheTypeItNames(t *testing.T) {
	if err := compileWhisker("type Age = int\nfn years(n int) int { return n }\nlet a Age = 3\nyears(a)\n"); err != nil {
		t.Fatalf("passing an alias of int as an int: %v", err)
	}
}

func TestAPureFunctionMayNotPrint(t *testing.T) {
	err := compileWhisker("pure fn f() { print(1) }\n")
	if err == nil || !strings.Contains(err.Error(), "pure function f must not call impure builtin print") {
		t.Fatalf("got %v, want the purity error trill gives", err)
	}
}

// TestAMethodReceivesItsReceiver builds and runs a method on a new type, and
// checks the receiver's name reaches the value the method was called on.
func TestAMethodReceivesItsReceiver(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "recv.wsk")
	program := `type X int

fn (x X) show() {
  print(x.value)
}

fn (x X) shadowed() {
  let x = "inner"
  print(x)
}

let x = X(7)
x.show()
X(8).show()
x.shadowed()
`
	if err := os.WriteFile(src, []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "recv")
	c := compiler.New(nil)
	c.SetDialect(dialect.Whisker)
	if err := c.Build(src, bin); err != nil {
		t.Fatalf("build: %v", err)
	}
	var out bytes.Buffer
	cmd := exec.Command(bin)
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got, want := out.String(), "7\n8\ninner\n"; got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
}
