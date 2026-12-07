package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

func compileSrc(t *testing.T, d *dialect.Dialect, src string) (string, error) {
	t.Helper()
	c := compiler.New(nil)
	name := "p.nyan"
	if d != nil {
		c.SetDialect(d)
		name = "p.wsk"
	}
	return c.CompileToGo(src, name)
}

const meowFlag = "nab go \"flag\"\nnyan n = flag.int(\"n\", 3, \"count\")\n"
const whiskerFlag = "import go \"flag\"\n\nn := flag.int(\"n\", 3, \"count\")\n"

// A pointer to a number is not a number: it is compared with (), read with
// .deref(), and refused where a number is wanted.
func TestPointerToANumberIsCheckedAsAPointer(t *testing.T) {
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
		want string // "" means it compiles
	}{
		{"meow compare with unit", nil, meowFlag + "nya(n == ())\nnya(n != ())\n", ""},
		{"meow deref is an int", nil, meowFlag + "nyan m int = n.deref() + 1\nnya(m)\n", ""},
		{"meow add", nil, meowFlag + "nya(n + 1)\n", "Cannot add *int and int"},
		{"meow add says deref", nil, meowFlag + "nya(n + 1)\n", ".deref()"},
		{"meow annotated binding", nil, meowFlag + "nyan m int = n\n", ".deref()"},
		{"meow multiply", nil, meowFlag + "nya(n * 2)\n", ".deref()"},
		{"meow int param takes int", nil, "nab go \"flag\"\nnyan p = flag.int(\"n\", 3, \"c\")\nnyan q = flag.string(\"s\", \"a\", \"c\")\nflag.int_var(5, \"n2\", 1, \"c\")\nflag.int_var((), \"n3\", 1, \"c\")\nflag.int_var(p, \"n4\", 1, \"c\")\n", ""},
		{"meow pointer param refuses text", nil, "nab go \"flag\"\nflag.int_var(\"x\", \"n2\", 1, \"c\")\n", "Argument 1: expected *int but got string"},
		{"whisker add", dialect.Whisker, whiskerFlag + "x := n + 1\n", "Cannot add *Int and Int"},
		{"whisker add says deref", dialect.Whisker, whiskerFlag + "x := n + 1\n", ".deref()"},
		{"whisker annotated binding", dialect.Whisker, whiskerFlag + "m Int := n\n", ".deref()"},
		{"whisker compare with unit", dialect.Whisker, whiskerFlag + "b := n == ()\n", ""},
		{"whisker deref", dialect.Whisker, whiskerFlag + "x := n.deref() + 1\n", ""},
		{"whisker pointer param refuses text", dialect.Whisker, "import go \"flag\"\n\nflag.intVar(\"x\", \"n2\", 1, \"c\")\n", "Argument 1: expected *Int but got String"},
		{"whisker pointer param takes int", dialect.Whisker, "import go \"flag\"\n\nflag.intVar(5, \"n2\", 1, \"c\")\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileSrc(t, tt.d, tt.src)
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("want it to compile, got %v", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("got %v, want an error containing %q", err, tt.want)
			}
		})
	}
}
