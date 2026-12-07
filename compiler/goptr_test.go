package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
)

func compileSrc(t *testing.T, src string) (string, error) {
	t.Helper()
	return compiler.New(nil).CompileToGo(src, "p.nyan")
}

const meowFlag = "nab go \"flag\"\nnyan n = flag.int(\"n\", 3, \"count\")\n"

// A pointer to a number is not a number: it is compared with (), read with
// .deref(), and refused where a number is wanted.
func TestPointerToANumberIsCheckedAsAPointer(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string // "" means it compiles
	}{
		{"meow compare with unit", meowFlag + "nya(n == ())\nnya(n != ())\n", ""},
		{"meow deref is an int", meowFlag + "nyan m int = n.deref() + 1\nnya(m)\n", ""},
		{"meow add", meowFlag + "nya(n + 1)\n", "Cannot add *int and int"},
		{"meow add says deref", meowFlag + "nya(n + 1)\n", ".deref()"},
		{"meow annotated binding", meowFlag + "nyan m int = n\n", ".deref()"},
		{"meow multiply", meowFlag + "nya(n * 2)\n", ".deref()"},
		{"meow int param takes int", "nab go \"flag\"\nnyan p = flag.int(\"n\", 3, \"c\")\nnyan q = flag.string(\"s\", \"a\", \"c\")\nflag.int_var(5, \"n2\", 1, \"c\")\nflag.int_var((), \"n3\", 1, \"c\")\nflag.int_var(p, \"n4\", 1, \"c\")\n", ""},
		{"meow pointer param refuses text", "nab go \"flag\"\nflag.int_var(\"x\", \"n2\", 1, \"c\")\n", "Argument 1: expected *int but got string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileSrc(t, tt.src)
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("want it to compile, got %v", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("got %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

// A pointer to a named kind passes where an interface its methods satisfy is
// wanted (*time.Duration is an expvar.Var), and two pointers are the same type
// only when the Go type pointed at is the same.
func TestPointerIdentityAndInterfaces(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string // "" means it compiles
	}{
		{"meow duration pointer is an expvar.Var", "nab go \"flag\"\nnab go \"expvar\"\nnyan p = flag.duration(\"timeout\", 0, \"t\")\nexpvar.publish(\"timeout\", p)\n", ""},
		{"meow int pointer is not an int64 pointer", "nab go \"flag\"\nnab go \"sync/atomic\"\nnyan p = flag.int(\"n\", 3, \"n\")\nnya(atomic.load_int64(p))\n", "the Go type pointed at is int, not int64"},
		{"meow int64 param still takes an int", "nab go \"sync/atomic\"\nnya(atomic.load_int64(5))\n", ""},
		{"meow int64 param takes unit", "nab go \"sync/atomic\"\nnya(atomic.load_int64(()))\n", ""},
		{"meow same pointer type passes", "nab go \"flag\"\nnyan p = flag.int(\"n\", 3, \"n\")\nflag.int_var(p, \"m\", 1, \"c\")\n", ""},
		{"meow pointer equality", meowFlag + "nya(n == n)\n", "Cannot compare *int and *int"},
		{"meow pointer equality says deref", meowFlag + "nya(n != n)\n", ".deref()"},
		{"meow pointer with unit left", meowFlag + "nya(() == n)\nnya(() != n)\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileSrc(t, tt.src)
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("want it to compile, got %v", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("got %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

// A pointer given where Go wants the number, and a pointer negated, name
// .deref(); an error that is not about a pointer says nothing of it.
func TestPointerErrorsNameDeref(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
		not  string
	}{
		{"go argument", "nab go \"strconv\"\n" + meowFlag + "nya(strconv.itoa(n))\n", ".deref()", ""},
		{"go argument deref is fine", "nab go \"strconv\"\n" + meowFlag + "nya(strconv.itoa(n.deref()))\n", "", ""},
		{"go argument not a pointer", "nab go \"strconv\"\nnya(strconv.itoa(\"x\"))\n", "expected int but got string", ".deref()"},
		{"negate", meowFlag + "nya(-n)\n", ".deref()", ""},
		{"negate deref is fine", meowFlag + "nya(-n.deref())\n", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileSrc(t, tt.src)
			if tt.want == "" {
				if err != nil {
					t.Errorf("want it to compile, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want an error containing %q", err, tt.want)
			}
			if tt.not != "" && strings.Contains(err.Error(), tt.not) {
				t.Errorf("got %v, want no %q", err, tt.not)
			}
		})
	}
}
