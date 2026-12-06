package checker_test

import (
	"strings"
	"testing"
)

func TestUIntNeverMixesWithInt(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"add":      {"nyan x = 1u + 1\n", "Cannot add uint and int"},
		"subtract": {"nyan x = 1 - 1u\n", "Cannot subtract int and uint"},
		"multiply": {"nyan x = 1u * 2\n", "Cannot multiply uint and int"},
		"divide":   {"nyan x = 1u / 2\n", "Cannot divide uint and int"},
		"modulo":   {"meow f(h uint) uint { bring h % 1024 }\n", "Cannot modulo uint and int"},
		"compare":  {"nyan x = 1u < 2\n", "Cannot compare uint and int"},
		"equal":    {"nyan x = 1u == 1\n", "Cannot compare uint and int"},
		"float":    {"nyan x = 1u + 1.5\n", "Cannot add uint and float"},
		"binding":  {"nyan x int = 1u\n", "uint"},
		"negate":   {"nyan x = -1u\n", "Cannot negate uint"},
	} {
		_, errs := check(t, tc.src)
		if !strings.Contains(messages(errs), tc.want) {
			t.Errorf("%s: errors %q, want %q", name, messages(errs), tc.want)
		}
	}
}

func TestUIntArithmeticAndComparisonCheck(t *testing.T) {
	src := "meow f(h uint) uint { bring (h * 31u + 7u) % 1024u - h / 2u }\nnyan b = f(1u) < 5u\nnyan c = 1u == 1u\n"
	if _, errs := check(t, src); len(errs) > 0 {
		t.Errorf("errors: %v", errs)
	}
}

func TestWhiskerUIntIsSpelledUInt(t *testing.T) {
	errs := wskCheck(t, "fn f(h UInt) UInt { return h % 1024 }\n")
	if !strings.Contains(messages(errs), "Cannot modulo UInt and Int") {
		t.Errorf("errors %q, want Cannot modulo UInt and Int", messages(errs))
	}
	if errs := wskCheck(t, "fn f(h UInt) UInt { return h % 1024u }\n"); len(errs) > 0 {
		t.Errorf("errors: %v", errs)
	}
}

// The Go sized names that are a UInt now say so, and the narrow ones still say Int.
func TestWhiskerRefusedSizedNamesPointToUIntOrInt(t *testing.T) {
	for name, want := range map[string]string{"uint64": "write UInt", "uintptr": "write UInt", "uint8": "write Int", "int64": "write Int"} {
		errs := wskCheck(t, "fn f(x "+name+") Int { return 1 }\n")
		if !strings.Contains(messages(errs), want) {
			t.Errorf("%s: errors %q, want %q", name, messages(errs), want)
		}
	}
}

func TestUIntConversionsAreTyped(t *testing.T) {
	ok := "nyan a hunt[uint] = sheathe(5)\nnyan b hunt[int] = unsheathe(5u)\nnyan c = fluff(5u)\nnyan d string = voice(5u)\nnyan e float = fluff(1)\n"
	if _, errs := check(t, ok); len(errs) > 0 {
		t.Errorf("errors: %v", errs)
	}
	for name, tc := range map[string]struct{ src, want string }{
		"sheathe wants int":    {"nyan a = sheathe(5u)\n", "sheathe takes an Int"},
		"unsheathe wants uint": {"nyan a = unsheathe(5)\n", "unsheathe takes a UInt"},
		"result is option":     {"nyan a uint = sheathe(5)\n", "uint"},
	} {
		_, errs := check(t, tc.src)
		if !strings.Contains(messages(errs), tc.want) {
			t.Errorf("%s: errors %q, want %q", name, messages(errs), tc.want)
		}
	}
	wsk := "fn f(n Int, u UInt) Option[UInt] { return toUInt(n) }\nfn g(u UInt) Option[Int] { return toInt(u) }\nfn h(u UInt) Float { return toFloat(u) }\n"
	if errs := wskCheck(t, wsk); len(errs) > 0 {
		t.Errorf("whisker errors: %v", errs)
	}
	errs := wskCheck(t, "fn f(u UInt) Option[Int] { return toInt(1) }\n")
	if !strings.Contains(messages(errs), "toInt takes a UInt, but this is Int") {
		t.Errorf("whisker errors %q", messages(errs))
	}
}
