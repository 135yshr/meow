package checker_test

import (
	"strings"
	"testing"
)

// A bare name on the right of a pipe is a call of it, so it is checked the way
// a call is (#239).
func TestABareNameAfterAPipeIsCheckedLikeACall(t *testing.T) {
	rejected := map[string]string{
		"may-fail function": wskParse + "fn piped(s string) int { return s |> parse }\n",
		"fail":              "fn f(s string) int {\n  \"boom\" |> fail\n  return 1\n}\n",
		"wrong kind":        wskKinds + "fn f(s string) int | ParseError {\n  \"text\" |> fail\n  return 1\n}\n",
		"typed binding":     wskParse + "k int := \"\" |> parse\n",
	}
	for name, src := range rejected {
		if got := wskErrs(t, src); !strings.Contains(got, "fail") && !strings.Contains(got, "declared") {
			t.Errorf("%s: errors = %q, want one about the failure", name, got)
		}
	}
	// The call form was always rejected: the two agree.
	call := wskErrs(t, wskParse+"fn piped(s string) int { return s |> parse() }\n")
	bare := wskErrs(t, wskParse+"fn piped(s string) int { return s |> parse }\n")
	if call == "" || bare == "" {
		t.Errorf("call form %q, bare form %q: both should be rejected", call, bare)
	}
	for name, src := range map[string]string{
		"declared":  wskParse + "fn piped(s string) int | error { return s |> parse }\n",
		"handled":   wskParse + "fn piped(s string) int { return s |> parse catch 0 }\n",
		"fail kind": wskKinds + "fn f(s string) int | ParseError {\n  Empty |> fail\n  return 1\n}\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

func TestAMeowBareNameAfterAPipeIsChecked(t *testing.T) {
	src := "meow parse(s string) int | furball {\n  sniff (s == \"\") { hiss(\"e\") }\n  bring 1\n}\nmeow piped(s string) int {\n  bring s |=| parse\n}\n"
	if got := checkErrors(t, src); !strings.Contains(got, "may fail") {
		t.Errorf("errors = %q", got)
	}
}

// The argument of fail is the value piped into it, so a piped value is not "0
// arguments" (#239).
func TestFailWithAPipedArgumentIsNotCountedAsNone(t *testing.T) {
	src := wskKinds + "fn f(s string) int | ParseError {\n  Empty |> fail()\n  return 1\n}\n"
	if got := wskErrs(t, src); got != "" {
		t.Errorf("unexpected errors:\n%s", got)
	}
}

// A typed binding at the top of a file says its value is what it says: an
// expression made of a call that may fail is checked as the call alone is.
func TestATopLevelTypedBindingIsCheckedWhatEverFormTheCallTakes(t *testing.T) {
	for name, src := range map[string]string{
		"direct":     wskParse + "n int := parse(\"\")\n",
		"arithmetic": wskParse + "m int := parse(\"\") + 1\n",
		"piped":      wskParse + "k int := \"\" |> parse\n",
		"piped call": wskParse + "k int := \"\" |> parse()\n",
	} {
		if got := wskErrs(t, src); !strings.Contains(got, "may fail") {
			t.Errorf("%s: errors = %q, want one about the call that may fail", name, got)
		}
	}
	for name, src := range map[string]string{
		"handled":    wskParse + "n int := parse(\"\") catch 0\n",
		"arithmetic": wskParse + "m int := (parse(\"\") catch 0) + 1\n",
		"piped":      wskParse + "k int := \"\" |> parse catch 0\n",
	} {
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}
