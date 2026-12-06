package compiler_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A Go named type the checker reads as a number (time.Duration as an int,
// reflect.Kind as a uint) is that number where a typed function returns it:
// the generated Go must unbox the value the bridge gave, not return it boxed.
func TestAGoNamedNumberIsReturnedFromATypedFunction(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"Duration as an int", "nab go \"time\"\nmeow plain() int {\n  time.second\n}\nnya(plain())\n", "1000000000\n"},
		{"Kind as a uint", "nab go \"reflect\"\nmeow kind() uint {\n  reflect.string\n}\nnya(kind())\n", "24\n"},
		// What a Go method answers takes another path through codegen.
		{"a method's Duration as an int", "nab go \"time\"\npounce meow gap() int {\n  time.unix(5, 0).sub(time.unix(2, 0))\n}\nnya(gap())\n", "3000000000\n"},
		{"a method's Kind as a uint", "nab go \"reflect\"\npounce meow kind() uint {\n  reflect.type_of(1).kind()\n}\nnya(kind())\n", "6\n"}, // a meow int is an int64 in Go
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
