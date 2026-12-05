package checker_test

import (
	"strings"
	"testing"
)

// What comes from outside the program is a result: reading text as a number,
// a file, a request. Each has to be handled where it is used.
func TestWhatComesFromOutsideIsAResultToHandle(t *testing.T) {
	for name, src := range map[string]string{
		"text as a number":  "nyan n = to_int(\"42\") + 1\n",
		"text as a float":   "nyan n = to_float(\"4.2\") + 1.0\n",
		"a file's text":     "nab \"file\"\nnyan t = file.snoop(\"a.txt\")\nnya(upper(t))\n",
		"a file's lines":    "nab \"file\"\nnyan ls = file.stalk(\"a.txt\")\nnya(len(ls) + 1)\n",
		"a statement alone": "nab \"file\"\nfile.snoop(\"a.txt\")\n",
	} {
		if got := checkErrors(t, src); !strings.Contains(got, "may fail") {
			t.Errorf("%s: errors = %q, want it to say the call may fail", name, got)
		}
	}
	for name, src := range map[string]string{
		"to_int caught":     "nyan n = to_int(\"42\") ~> 0\nnya(n + 1)\n",
		"to_int passed on":  "meow f(s string) int | furball {\n  bring to_int(s)?\n}\nnya(f(\"1\") ~> 0)\n",
		"snoop caught":      "nab \"file\"\nnya(upper(file.snoop(\"a.txt\") ~> \"\"))\n",
		"stalk passed on":   "nab \"file\"\nmeow f() int | furball {\n  nyan ls = file.stalk(\"a.txt\")?\n  bring len(ls)\n}\nnya(f() ~> 0)\n",
		"http handled":      "nab \"http\"\nnya(http.pounce(\"http://x\") ~> \"down\")\n",
		"a number needs no": "nya(to_int(3.7) + 1)\nnya(to_float(2) + 1.0)\nnya(to_int(yarn) + 1)\n",
	} {
		if got := checkErrors(t, src); got != "" {
			t.Errorf("%s: unexpected errors: %s", name, got)
		}
	}
}

// A conversion whose argument is known to be a number cannot fail, so it is
// not a result and there is nothing to catch.
func TestAConversionThatCannotFailIsNotAResult(t *testing.T) {
	if got := checkErrors(t, "nya(to_int(3.7) ~> 0)\n"); !strings.Contains(got, "cannot fail") {
		t.Errorf("errors = %q, want a catch of to_int(3.7) refused", got)
	}
	if got := wskErrs(t, "print(int(3.7) catch 0)\n"); !strings.Contains(got, "cannot fail") {
		t.Errorf("errors = %q, want a catch of int(3.7) refused", got)
	}
	if got := wskErrs(t, "print((int(\"42\") catch 0) + 1)\nprint(uint8(\"7\") catch 0)\n"); got != "" {
		t.Errorf("unexpected errors: %s", got)
	}
}

// Anything known not to be a result is refused by catch, not only a literal.
func TestCatchOfAnythingThatCannotFailIsRefused(t *testing.T) {
	for name, src := range map[string]string{
		"a call":        "nya(len(\"abc\") ~> 0)\n",
		"a typed name":  "meow f(n int) int {\n  bring n ~> 0\n}\n",
		"an arithmetic": "nya((1 + 2) ~> 0)\n",
	} {
		if got := checkErrors(t, src); !strings.Contains(got, "cannot fail") {
			t.Errorf("%s: errors = %q, want it refused", name, got)
		}
	}
}

// A predicate that returns a result is not a predicate: filter wants a bool.
func TestAPredicateThatMayFailIsRefused(t *testing.T) {
	src := "meow ok(n int) bool | furball {\n  sniff (n < 0) { bring hiss(\"neg\") }\n  bring n > 1\n}\nnya(picky([1, 2], ok))\n"
	if got := checkErrors(t, src); !strings.Contains(got, "may fail") {
		t.Errorf("errors = %q, want the predicate refused", got)
	}
}
