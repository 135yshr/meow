package compiler_test

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A Go constant that fits a uint64 but not an int64 is a UInt: it prints as
// itself, and takes part in UInt arithmetic, in both dialects and in a typed
// function as well as at the top level.
func TestGoConstantPastInt64IsAUInt(t *testing.T) {
	tests := []struct {
		name string
		d    *dialect.Dialect
		src  string
	}{
		{"meow", dialect.Meow, "nab go \"math\"\nnya(math.max_uint64)\nnya(math.max_uint64 % 1024u)\nnya(math.MaxUint64)\n"},
		{"whisker", dialect.Whisker, "import go \"math\"\n\nprint(math.maxUint64)\nprint(math.maxUint64 % 1024u)\nprint(math.maxUint64)\n"},
		{"meow typed", dialect.Meow, "nab go \"math\"\nmeow low(x uint) uint {\n  bring x % 1024u\n}\nnya(math.max_uint64)\nnya(low(math.max_uint64))\nnya(math.MaxUint64)\n"},
		{"whisker typed", dialect.Whisker, "import go \"math\"\n\nfn low(x UInt) UInt {\n  x % 1024u\n}\nprint(math.maxUint64)\nprint(low(math.maxUint64))\nprint(math.maxUint64)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runBinary(t, tt.d, tt.src)
			want := "18446744073709551615\n1023\n18446744073709551615\n"
			if got.status != 0 || got.stdout != want {
				t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
			}
		})
	}
}
