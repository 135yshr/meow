package compiler_test

import (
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
	err := compileWhisker("type Age Int\nfn years(n Int) Int { return n }\na := Age(3)\nprint(years(a))\n")
	if err == nil {
		t.Fatal("passing an Age where an int is wanted compiled, want a type error")
	}
}

func TestAnAliasIsTheTypeItNames(t *testing.T) {
	if err := compileWhisker("type Age = Int\nfn years(n Int) Int { return n }\na Age := 3\nprint(years(a))\n"); err != nil {
		t.Fatalf("passing an alias of int as an int: %v", err)
	}
}

func TestAPureFunctionMayNotPrint(t *testing.T) {
	err := compileWhisker("fn f() { print(1) }\n")
	if err == nil || !strings.Contains(err.Error(), "function f is pure, so it cannot call print") {
		t.Fatalf("got %v, want the effect error", err)
	}
}

// A member call on a value from a Go package is a call into Go and stays: only
// a call on a value of a type the program declares is refused. Compiled
// programs only: the playground has no Go.
func TestAMemberCallOnAGoValueStillWorks(t *testing.T) {
	for _, tt := range []struct {
		d   *dialect.Dialect
		src string
	}{
		{dialect.Meow, "nab go \"strings\"\nnyan r = strings.new_replacer(\"a\", \"b\")\nnya(r.replace(\"aaa\"))\nnya(\"aca\" |=| r.replace)\n"},
		{dialect.Whisker, "import go \"strings\"\nr := strings.newReplacer(\"a\", \"b\")\nprint(r.replace(\"aaa\"))\nprint(\"aca\" |> r.replace)\n"},
	} {
		got := runBinary(t, tt.d, tt.src)
		if got.status != 0 || got.stdout != "bbb\nbcb\n" {
			t.Errorf("%s: status %d, stdout %q, stderr %q", tt.d.Name, got.status, got.stdout, got.stderr)
		}
	}
}

// A call that looks like a method on a value of a declared type is the error
// that says what to write, in each dialect's own words.
func TestAMethodCallOnADeclaredTypeIsRefused(t *testing.T) {
	for _, tt := range []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, "kitty Cat { name: string }\nnya(Cat(\"x\").shout())\n", "e.g. meow area(s Shape) float, and call it as area(s) or s |=| area"},
		{dialect.Whisker, "type Cat struct { name String }\nprint(Cat(\"x\").shout())\n", "e.g. fn area(s Shape) Float, and call it as area(s) or s |> area"},
	} {
		c := compiler.New(nil)
		c.SetDialect(tt.d)
		_, err := c.CompileToGo(tt.src, "prog"+tt.d.Ext)
		if err == nil || !strings.Contains(err.Error(), "methods are gone") || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got %v, want an error containing %q", tt.d.Name, err, tt.want)
		}
	}
}
