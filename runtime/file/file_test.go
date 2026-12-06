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

// failure is the FileError an Err holds: the name of its variant and its fields.
func failure(t *testing.T, v meowrt.Value) (string, map[string]meowrt.Value) {
	t.Helper()
	if !meowrt.IsErr(v) {
		t.Fatalf("expected an Err, got %s", v)
	}
	k, ok := meowrt.TryError(v).(*meowrt.Kitty)
	if !ok || k.Sum != "FileError" {
		t.Fatalf("expected a FileError, got %s", meowrt.TryError(v))
	}
	return k.TypeName, k.Fields
}

func TestSnoopNotFound(t *testing.T) {
	name, fields := failure(t, file.Snoop(meowrt.NewString("/nonexistent/path.txt")))
	if name != "NotFound" || fields["path"].String() != "/nonexistent/path.txt" {
		t.Fatalf("expected NotFound(path), got %s %v", name, fields)
	}
}

func TestSnoopPermissionDenied(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read anything")
	}
	p := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(p, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	name, fields := failure(t, file.Snoop(meowrt.NewString(p)))
	if name != "PermissionDenied" || fields["path"].String() != p {
		t.Fatalf("expected PermissionDenied(path), got %s %v", name, fields)
	}
}

func TestSnoopOfADirectoryIsFailed(t *testing.T) {
	dir := t.TempDir()
	name, fields := failure(t, file.Snoop(meowrt.NewString(dir)))
	if name != "Failed" || fields["path"].String() != dir || fields["message"].String() == "" {
		t.Fatalf("expected Failed(path, message), got %s %v", name, fields)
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
	name, _ := failure(t, file.Stalk(meowrt.NewString("/nonexistent/path.txt")))
	if name != "NotFound" {
		t.Fatalf("expected NotFound, got %s", name)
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
	name, fields := failure(t, file.Stalk(meowrt.NewString(p)))
	if name != "Failed" || fields["path"].String() != p || !strings.Contains(fields["message"].String(), "1 MiB") {
		t.Errorf("want Failed naming the path and limit, got %s %v", name, fields)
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
	if k, ok := v.(*meowrt.Kitty); ok && k.Sum == meowrt.SumResult && k.TypeName == meowrt.VariantOk {
		return meowrt.TryValue(v)
	}
	return v
}
