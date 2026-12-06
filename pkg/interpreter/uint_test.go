package interpreter

import (
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A Go uint64 is a UInt in the interpreter too: it goes in as one and comes
// out as one.
func TestGoUint64IsAUInt(t *testing.T) {
	table := GoPackages{
		"strconv": {"FormatUint": reflect.ValueOf(strconv.FormatUint)},
		"math":    {"MaxUint64": reflect.ValueOf(uint64(math.MaxUint64)), "Float64bits": reflect.ValueOf(math.Float64bits)},
	}
	out, err := runGo(t, dialect.Whisker, table, "import go \"strconv\"\nimport go \"math\"\nprint(strconv.formatUint(255u, 2), math.float64bits(1.5) % 1000u)\n")
	if err != nil || out != "11111111 656\n" {
		t.Errorf("got %q, %v", out, err)
	}
}
