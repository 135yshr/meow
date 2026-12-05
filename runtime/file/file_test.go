package file_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/runtime/file"
	"github.com/135yshr/meow/runtime/meowrt"
)

func TestSnoop(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(path, []byte("hello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := flat(file.Snoop(meowrt.NewString(path)))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "hello world" {
		t.Errorf("expected %q, got %q", "hello world", s.Val)
	}
}

func TestSnoopCRLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "crlf.txt")
	if err := os.WriteFile(path, []byte("hello world\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := flat(file.Snoop(meowrt.NewString(path)))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "hello world" {
		t.Errorf("expected %q, got %q", "hello world", s.Val)
	}
}

func TestSnoopNotFound(t *testing.T) {
	v := flat(file.Snoop(meowrt.NewString("/nonexistent/path.txt")))
	if _, ok := v.(*meowrt.Furball); !ok {
		t.Fatalf("expected Furball, got %T", v)
	}
}

func TestSnoopNonString(t *testing.T) {
	expectDefect(t, func() { flat(file.Snoop(meowrt.NewInt(42))) })
}

func TestStalk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lines.txt")
	if err := os.WriteFile(path, []byte("alpha\nbeta\ngamma\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := flat(file.Stalk(meowrt.NewString(path)))
	lst, ok := result.(*meowrt.List)
	if !ok {
		t.Fatalf("expected List, got %T", result)
	}
	if lst.Len() != 3 {
		t.Fatalf("expected 3 lines, got %d", lst.Len())
	}
	expected := []string{"alpha", "beta", "gamma"}
	for i, want := range expected {
		str, ok := lst.Get(i).(*meowrt.String)
		if !ok {
			t.Fatalf("line[%d]: expected *meowrt.String, got %T", i, lst.Get(i))
		}
		if str.Val != want {
			t.Errorf("line[%d]: expected %q, got %q", i, want, str.Val)
		}
	}
}

func TestStalkEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	result := flat(file.Stalk(meowrt.NewString(path)))
	lst, ok := result.(*meowrt.List)
	if !ok {
		t.Fatalf("expected List, got %T", result)
	}
	if lst.Len() != 0 {
		t.Errorf("expected 0 lines, got %d", lst.Len())
	}
}

func TestStalkNotFound(t *testing.T) {
	v := flat(file.Stalk(meowrt.NewString("/nonexistent/path.txt")))
	if _, ok := v.(*meowrt.Furball); !ok {
		t.Fatalf("expected Furball, got %T", v)
	}
}

func TestStalkNonString(t *testing.T) {
	expectDefect(t, func() { flat(file.Stalk(meowrt.NewInt(42))) })
}

func TestSnoopStripsOnlyOneTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	for content, want := range map[string]string{"x\r\n\r\n": "x\r\n", "a\n\n\n": "a\n\n", "b\r\n": "b", "c": "c"} {
		p := filepath.Join(dir, "f")
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		s, ok := flat(file.Snoop(meowrt.NewString(p))).(*meowrt.String)
		if !ok || s.Val != want {
			t.Errorf("snoop(%q) = %v, want %q", content, s, want)
		}
	}
}

func TestStalkLineLimit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f")
	line := func(n int) []byte { return append(bytes.Repeat([]byte("a"), n), '\n') }
	if err := os.WriteFile(p, line(1<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	if l, ok := flat(file.Stalk(meowrt.NewString(p))).(*meowrt.List); !ok || l.Len() != 1 {
		t.Errorf("a line of exactly 1 MiB must be accepted")
	}
	if err := os.WriteFile(p, line(1<<20+1), 0o644); err != nil {
		t.Fatal(err)
	}
	f, ok := flat(file.Stalk(meowrt.NewString(p))).(*meowrt.Furball)
	if !ok || !strings.Contains(f.Message, p) || !strings.Contains(f.Message, "1 MiB") {
		t.Errorf("want a Furball naming the path and limit, got %v", f)
	}
}

// expectDefect fails the test unless fn ends in a defect: a call made wrongly
// is the program's mistake, which nothing can catch.
func expectDefect(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if v, ok := meowrt.AsViolation(r); !ok || v.Kind != meowrt.KindDefect {
			t.Fatalf("recovered %#v, want a defect", r)
		}
	}()
	fn()
	t.Fatal("did not end in a defect")
}

// flat is what a call came back with: the value inside an Ok, or the error
// inside an Err, so that a test reads either as it is.
func flat(v meowrt.Value) meowrt.Value {
	if meowrt.IsErr(v) {
		return meowrt.TryError(v)
	}
	if k, ok := v.(*meowrt.Kitty); ok && k.Sum == "Result" && k.TypeName == "Ok" {
		return meowrt.TryValue(v)
	}
	return v
}
