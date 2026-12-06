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
