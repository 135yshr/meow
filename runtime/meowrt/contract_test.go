package meowrt

import (
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

// violation runs fn and answers the Violation it panicked with.
func violation(t *testing.T, fn func()) (v *Violation) {
	t.Helper()
	defer func() {
		r := recover()
		var ok bool
		if v, ok = AsViolation(r); !ok {
			t.Fatalf("panicked with %#v, want a *Violation", r)
		}
	}()
	fn()
	t.Fatal("did not panic")
	return nil
}

func whiskerWords() map[string]string {
	return map[string]string{"Hiss!": "error:", "nya~": "", "Yowl!": "contract violated:", "beg": "requires", "vow": "ensures", "prey": "result"}
}

func TestViolatedWhisker(t *testing.T) {
	defer UseWords(nil)
	UseWords(whiskerWords())
	v := violation(t, func() {
		Violated(KindBeg, "clamp", "lo <= hi", "main.wsk:20:7", "lo", NewInt(5), "hi", NewInt(2))
	})
	want := "main.wsk:20:7: contract violated: clamp requires lo <= hi\n  lo = 5\n  hi = 2"
	if got := v.Report(); got != want {
		t.Errorf("report:\n%s\nwant:\n%s", got, want)
	}
}

func TestViolatedMeow(t *testing.T) {
	tests := []struct {
		name string
		kind string
		fn   string
		cl   string
		pos  string
		kv   []any
		want string
	}{
		{"beg", KindBeg, "clamp", "lo <= hi", "main.nyan:20:7",
			[]any{"lo", NewInt(5), "hi", NewInt(2)},
			"main.nyan:20:7: Yowl! clamp's beg was ignored: lo <= hi, nya~\n  lo = 5\n  hi = 2"},
		{"vow", KindVow, "abs", "prey >= 0", "math.nyan:3:1",
			[]any{"prey", NewInt(-3), "x", NewInt(-3)},
			"math.nyan:3:1: Yowl! abs broke its vow: prey >= 0, nya~\n  prey = -3\n  x = -3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := violation(t, func() { Violated(tt.kind, tt.fn, tt.cl, tt.pos, tt.kv...) })
			if got := v.Report(); got != tt.want {
				t.Errorf("report:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestViolationValueFields(t *testing.T) {
	v := violation(t, func() {
		Violated(KindBeg, "clamp", "lo <= hi", "main.nyan:1:1", "lo", NewInt(5), "hi", NewInt(2))
	})
	k := v.Value().(*Kitty)
	for field, want := range map[string]string{
		"kind": "beg", "function": "clamp", "clause": "lo <= hi", "position": "main.nyan:1:1",
	} {
		if got := k.Fields[field].(*String).Val; got != want {
			t.Errorf("%s = %q, want %q", field, got, want)
		}
	}
	values := k.Fields["values"].(*Map)
	if got, _ := values.Get("lo"); got.String() != "5" {
		t.Errorf("values.lo = %v", got)
	}
}

func TestViolationShowsLongValuesCutButKeepsThemWhole(t *testing.T) {
	long := strings.Repeat("x", 200)
	v := violation(t, func() { Violated(KindBeg, "f", "c", "p:1:1", "s", NewString(long)) })
	line := strings.Split(v.Report(), "\n")[1]
	// "  s = " then the quoted string cut at 80 characters and closed, then the
	// ellipsis.
	if want := "  s = " + `"` + strings.Repeat("x", 78) + `"` + "…"; line != want {
		t.Errorf("line = %q, want %q", line, want)
	}
	whole := v.Value().(*Kitty).Fields["values"].(*Map).Items["s"].(*String).Val
	if whole != long {
		t.Errorf("the values field was cut to %d characters", len(whole))
	}
}

func TestViolationIsNotCaughtByGag(t *testing.T) {
	thunk := NewFunc("t", func(...Value) Value {
		Violated(KindBeg, "f", "c", "p:1:1")
		return NewNil()
	})
	for name, call := range map[string]func(){
		"gag":     func() { Gag(thunk) },
		"~> expr": func() { GagOr(thunk, NewInt(0)) },
		"~> err":  func() { GagWith(thunk, NewFunc("h", func(...Value) Value { return NewInt(0) })) },
	} {
		t.Run(name, func(t *testing.T) { _ = violation(t, call) })
	}
}

func TestViolationIsNotAFurball(t *testing.T) {
	v := violation(t, func() { Violated(KindVow, "f", "c", "p:1:1") })
	if _, ok := any(v).(Value); ok {
		t.Error("a violation must not be a Value, or something would treat it as an error")
	}
}

func TestViolationPassesTheGoBridge(t *testing.T) {
	// A Go package calling back into the program is the program's defect too.
	_ = violation(t, func() {
		callAndRecover("f", reflect.ValueOf(func() { Violated(KindBeg, "f", "c", "p:1:1") }), nil)
	})
}

func TestTakeSiteReadsTheNotedCallOnce(t *testing.T) {
	Here("main.nyan:5:1")
	if got := TakeSite(); got != "main.nyan:5:1" {
		t.Errorf("with nothing noted, the statement: got %q", got)
	}
	_ = Site("main.nyan:5:9", 1)
	if got := TakeSite(); got != "main.nyan:5:9" {
		t.Errorf("the noted call: got %q", got)
	}
	if got := TakeSite(); got != "main.nyan:5:1" {
		t.Errorf("a call is noted once: got %q", got)
	}
	_ = Site("stale", 1)
	Here("main.nyan:6:1")
	if got := TakeSite(); got != "main.nyan:6:1" {
		t.Errorf("a statement that starts clears a call noted before it: got %q", got)
	}
}

func TestRunMainEndsWithStatus3OnAViolation(t *testing.T) {
	got := withFakeExit(t)
	stderr := captureStderr(t, func() {
		RunMain(func() Value {
			Violated(KindBeg, "clamp", "lo <= hi", "main.nyan:20:7", "lo", NewInt(5), "hi", NewInt(2))
			return NewNil()
		})
	})
	if *got != 3 {
		t.Errorf("exit status %d, want 3", *got)
	}
	if want := "main.nyan:20:7: Yowl! clamp's beg was ignored: lo <= hi, nya~\n  lo = 5\n  hi = 2\n"; stderr != want {
		t.Errorf("stderr:\n%s\nwant:\n%s", stderr, want)
	}
}

func TestRunMainKeepsStatus1ForAnUnhandledError(t *testing.T) {
	got := withFakeExit(t)
	captureStderr(t, func() {
		RunMain(func() Value { return NewFurball("Hiss! boom, nya~") })
	})
	if *got != 1 {
		t.Errorf("exit status %d, want 1", *got)
	}
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	defer func() { os.Stderr = old }()
	fn()
	w.Close()
	b, _ := io.ReadAll(r)
	return string(b)
}
