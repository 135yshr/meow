package compiler_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/dialect"
)

// A Go named number keeps its Go type through arithmetic (#324), also in a
// function the checker types fully, where the arithmetic is otherwise done on
// native Go numbers: the result has to be a Duration there too, and a number
// where an int is wanted.
func TestAGoNamedNumberKeepsItsTypeInATypedFunction(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"a plain int times a unit, then a method", "nab go \"time\"\npounce meow wait(n int) string {\n  nyan d = n * time.second\n  d.string()\n}\nnya(wait(7))\n", "7s\n"},
		{"a unit times a plain int, then a method", "nab go \"time\"\npounce meow wait(n int) string {\n  nyan d = time.second * n\n  d.string()\n}\nnya(wait(90))\n", "1m30s\n"},
		{"the method on the product itself", "nab go \"time\"\npounce meow wait(n int) string {\n  (n * time.second).string()\n}\nnya(wait(90))\n", "1m30s\n"},
		{"negated", "nab go \"time\"\npounce meow wait(n int) string {\n  (-(n * time.second)).string()\n}\nnya(wait(2))\n", "-2s\n"},
		{"a negated product held in a name", "nab go \"time\"\npounce meow wait(n int) string {\n  nyan d = -(n * time.second)\n  d.string()\n}\nnya(wait(2))\n", "-2s\n"},
		{"as an int where an int is returned", "nab go \"time\"\npounce meow nanos(n int) int {\n  n * time.second\n}\nnya(nanos(2))\n", "2000000000\n"},
		{"divided by a unit into an int", "nab go \"time\"\npounce meow whole(n int) int {\n  nyan d = n * time.second\n  d / time.millisecond\n}\nnya(whole(2))\n", "2000\n"},
		{"as the argument of a typed function", "nab go \"time\"\npounce meow twice(x int) int { x * 2 }\npounce meow f(n int) int {\n  twice(n * time.second)\n}\nnya(f(1))\n", "2000000000\n"},
		{"compared", "nab go \"time\"\npounce meow longer(n int) bool {\n  n * time.second > time.minute\n}\nnya(longer(90))\nnya(longer(30))\n", "true\nfalse\n"},
		{"a declared int", "nab go \"time\"\npounce meow f(n int) int {\n  nyan x int = n * time.second\n  x + 1\n}\nnya(f(1))\n", "1000000001\n"},
		{"a float named type", "nab go \"time\"\npounce meow secs(n int) float {\n  (n * time.second).seconds()\n}\nnya(secs(90))\n", "90\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runBinary(t, dialect.Meow, tt.src)
			if got.status != 0 || got.stdout != tt.want {
				t.Errorf("status %d, stdout %q, stderr %q, want %q", got.status, got.stdout, got.stderr, tt.want)
			}
		})
	}
}

// The same program, written in Whisker.
func TestAGoNamedNumberKeepsItsTypeInWhisker(t *testing.T) {
	src := "import go \"time\"\n\nfn wait(n Int) String {\n  d := n * time.second\n  d.string()\n}\n\nprint(wait(90))\nprint((time.second * 90).string())\nprint((90 * time.second).string())\n"
	got := runBinary(t, dialect.Whisker, src)
	if got.status != 0 || got.stdout != "1m30s\n1m30s\n1m30s\n" {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}

// Two different named types are refused before the program is built.
func TestGoNamedNumbersOfDifferentTypesAreRefused(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.nyan")
	if err := os.WriteFile(path, []byte("nab go \"time\"\nnya(time.second + time.january)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := compiler.New(nil).Build(path, filepath.Join(dir, "prog"))
	if err == nil || !strings.Contains(err.Error(), "Cannot add time.Duration and time.Month") {
		t.Fatalf("got %v, want the checker's refusal", err)
	}
}
