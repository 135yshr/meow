package compiler

import (
	"bytes"
	"flag"
	"go/importer"
	gotypes "go/types"
	"math"
	"math/bits"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/135yshr/meow/pkg/types"
	meow "github.com/135yshr/meow/runtime/meowrt"
)

// kindOf says whether a value the runtime made has the shape the checker says
// a value of type t has, or why not. The runtime is the truth: what the checker
// types has to be what the bridge builds.
func kindOf(t types.Type, v meow.Value) string {
	_, isUnit := v.(*meow.UnitValue)
	switch t := types.Unwrap(t).(type) {
	case types.AnyType:
		return ""
	case types.IntType:
		if _, ok := v.(*meow.Int); !ok {
			return "int, got " + v.Type()
		}
	case types.UIntType:
		if _, ok := v.(*meow.UInt); !ok {
			return "uint, got " + v.Type()
		}
	case types.FloatType:
		if _, ok := v.(*meow.Float); !ok {
			return "float, got " + v.Type()
		}
	case types.StringType:
		if _, ok := v.(*meow.String); !ok {
			return "string, got " + v.Type()
		}
	case types.BoolType:
		if _, ok := v.(*meow.Bool); !ok {
			return "bool, got " + v.Type()
		}
	case types.UnitType:
		if !isUnit {
			return "unit, got " + v.Type()
		}
	case types.ListType:
		// A nil slice is () when it comes back.
		l, ok := v.(*meow.List)
		if !ok {
			if isUnit {
				return ""
			}
			return "list, got " + v.Type()
		}
		for _, item := range l.Items {
			if why := kindOf(t.Elem, item); why != "" {
				return "list of " + why
			}
		}
	case types.MapType:
		if _, ok := v.(*meow.Map); !ok && !isUnit {
			return "basket, got " + v.Type()
		}
	case types.TupleType:
		tup, ok := v.(*meow.Tuple)
		if !ok || len(tup.Elems) != len(t.Elems) {
			return "tuple of " + strconv.Itoa(len(t.Elems)) + ", got " + v.Type()
		}
		for i, e := range tup.Elems {
			if why := kindOf(t.Elems[i], e); why != "" {
				return "element " + strconv.Itoa(i+1) + " " + why
			}
		}
	case types.GoType:
		if t.Repr != nil {
			return kindOf(t.Repr, v)
		}
		// A record is read into a basket and anything else is held; nil is ().
		switch v.(type) {
		case *meow.Map, *meow.Opaque, *meow.UnitValue:
		default:
			return "a record or a handle, got " + v.Type()
		}
	}
	return ""
}

// What the checker says a call gives back is what the runtime gives back, for
// the standard library functions that stand for each row of the mapping.
func TestTheMappingMatchesWhatTheRuntimeBuilds(t *testing.T) {
	str, num := meow.NewString, meow.NewInt
	rows := []struct {
		pkg, name string
		fn        any
		args      []meow.Value
	}{
		{"strings", "Count", strings.Count, []meow.Value{str("aa"), str("a")}},
		{"strings", "Contains", strings.Contains, []meow.Value{str("aa"), str("a")}},
		{"strings", "ToUpper", strings.ToUpper, []meow.Value{str("a")}},
		{"math", "Sqrt", math.Sqrt, []meow.Value{meow.NewFloat(4)}},
		{"math", "Float32frombits", math.Float32frombits, []meow.Value{num(0x3f800000)}},
		{"bytes", "ToUpper", bytes.ToUpper, []meow.Value{str("a")}},
		{"strings", "Fields", strings.Fields, []meow.Value{str("a b")}},
		// A nil slice comes back as ().
		{"strings", "SplitAfterN", strings.SplitAfterN, []meow.Value{str("a,b"), str(","), num(0)}},
		{"strings", "Cut", strings.Cut, []meow.Value{str("a=b"), str("=")}},
		{"strings", "IndexRune", strings.IndexRune, []meow.Value{str("abc"), num('b')}},
		{"unicode/utf8", "DecodeRuneInString", utf8.DecodeRuneInString, []meow.Value{str("abc")}},
		{"strconv", "Atoi", strconv.Atoi, []meow.Value{str("5")}},
		{"strconv", "Atoi", strconv.Atoi, []meow.Value{str("x")}},
		{"strconv", "ParseUint", strconv.ParseUint, []meow.Value{str("5"), num(10), num(64)}},
		{"strconv", "ParseFloat", strconv.ParseFloat, []meow.Value{str("1.5"), num(64)}},
		{"strconv", "ParseBool", strconv.ParseBool, []meow.Value{str("true")}},
		{"math/bits", "Reverse64", bits.Reverse64, []meow.Value{meow.NewUInt(1)}},
		{"math/bits", "Len64", bits.Len64, []meow.Value{meow.NewUInt(1)}},
		{"math/bits", "Reverse8", bits.Reverse8, []meow.Value{num(1)}},
		{"time", "ParseDuration", time.ParseDuration, []meow.Value{str("1s")}},
		{"time", "Now", time.Now, nil},
		{"time", "Sleep", time.Sleep, []meow.Value{num(0)}},
		{"net/url", "Parse", url.Parse, []meow.Value{str("http://a/b")}},
		{"net/url", "ParseQuery", url.ParseQuery, []meow.Value{str("a=1&b=2")}},
		{"net", "SplitHostPort", net.SplitHostPort, []meow.Value{str("a:80")}},
		{"os", "Setenv", os.Setenv, []meow.Value{str("MEOW_T"), str("1")}},
		{"os", "Remove", os.Remove, []meow.Value{str("/no/such/file")}},
		{"strings", "NewReader", strings.NewReader, []meow.Value{str("x")}},
		{"flag", "Bool", flag.Bool, []meow.Value{str("meow_t"), meow.NewBool(false), str("u")}},
	}
	imp := importer.Default()
	for _, row := range rows {
		pkg, err := imp.Import(row.pkg)
		if err != nil {
			t.Fatalf("%s: %v", row.pkg, err)
		}
		f := convertSignature(pkg.Scope().Lookup(row.name).Type().(*gotypes.Signature))
		if f == nil {
			t.Errorf("%s.%s has no signature", row.pkg, row.name)
			continue
		}
		value, fails := f.Outcome()
		got := meow.CallGo(row.pkg+"."+row.name, row.fn, row.args...)
		if k, isKitty := got.(*meow.Kitty); isKitty && fails {
			if meow.IsErr(got) {
				if why := kindOf(types.StringType{}, k.Fields["error"]); why != "" {
					t.Errorf("%s.%s: the failure should be a string: %s", row.pkg, row.name, why)
				}
				continue
			}
			got = k.Fields["value"]
		} else if fails {
			t.Errorf("%s.%s fails, so should answer a Result, got %s", row.pkg, row.name, got.Type())
			continue
		}
		if why := kindOf(value, got); why != "" {
			t.Errorf("%s.%s: the checker says %s; the runtime gives %s (%s)", row.pkg, row.name, value, got.Type(), why)
		}
	}
}
