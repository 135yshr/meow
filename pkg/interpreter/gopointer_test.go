package interpreter

import (
	"reflect"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// pointerTable has a Go function that gives a nil *int, one that gives a *int
// that is there, and one that changes what that points at.
func pointerTable() GoPackages {
	n := 3
	return GoPackages{
		"ptrs": {
			"None": reflect.ValueOf(func() *int { return nil }),
			"Some": reflect.ValueOf(func() *int { return &n }),
			"Set":  reflect.ValueOf(func(v int) { n = v }),
		},
	}
}

// A nil pointer comes across as (), a pointer that is there is held as the
// pointer and shows as its type, and .deref() reads it again each time.
func TestInterpreterReadsPointersToNumbers(t *testing.T) {
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
		want string
	}{
		{"meow nil", dialect.Meow, "nab go \"ptrs\"\nnya(ptrs.none() == ())\nnya(ptrs.some() == ())\n", "true\nfalse\n"},
		{"meow shows its type", dialect.Meow, "nab go \"ptrs\"\nnya(ptrs.some())\nnya(voice(ptrs.some()))\n", "<*int>\n<*int>\n"},
		{"meow deref reads again", dialect.Meow, "nab go \"ptrs\"\nnyan p = ptrs.some()\nnya(p.deref())\nptrs.set(9)\nnya(p.deref())\n", "3\n9\n"},
		{"whisker nil", dialect.Whisker, "import go \"ptrs\"\n\nprint(ptrs.none() == ())\nprint(ptrs.some() == ())\n", "true\nfalse\n"},
		{"whisker deref reads again", dialect.Whisker, "import go \"ptrs\"\n\np := ptrs.some()\nprint(p.deref())\nptrs.set(9)\nprint(p.deref())\n", "3\n9\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runGo(t, tt.d, pointerTable(), tt.src)
			if err != nil {
				t.Fatalf("run: %v\n%s", err, got)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInterpreterDerefOfNilIsADefect(t *testing.T) {
	for _, d := range []*dialect.Dialect{dialect.Meow, dialect.Whisker} {
		src := "nab go \"ptrs\"\nnya(ptrs.none().deref())\n"
		if d == dialect.Whisker {
			src = "import go \"ptrs\"\n\nprint(ptrs.none().deref())\n"
		}
		_, err := runGo(t, d, pointerTable(), src)
		if err == nil || !strings.Contains(err.Error(), "deref") {
			t.Errorf("%s: got %v, want a defect naming deref", d.Name, err)
		}
	}
}
