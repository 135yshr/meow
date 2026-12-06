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
