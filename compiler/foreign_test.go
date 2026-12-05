package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// Text read as a number is a result: handled where it is used, kept as an
// element when a function that reads it is mapped over a list.
func TestReadingTextAsANumberIsAResult(t *testing.T) {
	tests := []struct {
		d      *dialect.Dialect
		src    string
		stdout string
	}{
		{dialect.Meow, `nya(to_int("forty") ~> 0)
nya(to_int("42") ~> 0)
nya(to_int(3.7))
nyan rs = lick(["1", "b", "3"], to_int)
nya(rs[0] ~> -1, rs[1] ~> -1, rs[2] ~> -1)
nya(to_float("x") ~> err { "no: " + to_string(err) })
`, "0\n42\n3\n1 -1 3\nno: Hiss! Cannot read \"x\" as a Float, nya~\n"},
		{dialect.Whisker, `print(int("forty") catch 0)
print(int("42") catch 0)
print(int(3.7))
print(uint8("300") catch 7)
rs := map(["1", "b", "3"], int)
print(rs[0] catch -1, rs[1] catch -1, rs[2] catch -1)
print(float("x") catch e { "no: " + string(e) })
`, "0\n42\n3\n7\n1 -1 3\nno: error: Cannot read \"x\" as a Float\n"},
	}
	for _, tt := range tests {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if got.status != 0 || got.stdout != tt.stdout {
				t.Errorf("%s %s: status %d, stdout %q, want %q (stderr %q)", tt.d.Name, name, got.status, got.stdout, tt.stdout, got.stderr)
			}
		}
	}
}

// A builtin used wrongly is a defect, which nothing catches: status 3.
func TestBuiltinMisuseIsADefect(t *testing.T) {
	tests := []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, "nya(len(42))\n", "length"},
		{dialect.Meow, "nya(sort([1, \"a\"]))\n", "sort cannot order"},
		{dialect.Meow, "nya(replace(\"abc\", \"\", \"x\"))\n", "something to search for"},
		{dialect.Meow, "nya(to_bytes(42))\n", "Cannot convert"},
		{dialect.Whisker, "print(len(42))\n", "length"},
	}
	for _, tt := range tests {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if got.status != 3 || got.stdout != "" || !strings.Contains(got.stderr, tt.want) {
				t.Errorf("%s %s %q: status %d, stdout %q, stderr %q", tt.d.Name, name, tt.src, got.status, got.stdout, got.stderr)
			}
		}
	}
}

// A Go function that returns an error gives a result: the value, or the
// failure, handled like any other. The playground cannot reach Go, so this is
// the compiled program only.
func TestAGoFunctionThatReturnsAnErrorGivesAResult(t *testing.T) {
	src := `nab go "strconv"
nya(strconv.atoi("x") ~> -1)
nya(strconv.atoi("5") ~> -1)
nya(strconv.atoi("y") ~> err { "failed" })
`
	got := runBinary(t, dialect.Meow, src)
	if got.status != 0 || got.stdout != "-1\n5\nfailed\n" {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
	// Unhandled and used as a value, it is a defect rather than a quiet wrong answer.
	got = runBinary(t, dialect.Meow, "nab go \"strconv\"\nnya(strconv.atoi(\"x\") + 1)\n")
	if got.status != 3 {
		t.Errorf("used unhandled: status %d, stderr %q, want 3", got.status, got.stderr)
	}
}

// Reading a file is a result: a file that is not there is a failure to handle,
// and a file that is there gives its text. The playground has no files, so
// this is the compiled program only.
func TestReadingAFileIsAResult(t *testing.T) {
	src := `nab "file"
nya(file.snoop("/no/such/file.txt") ~> "none")
nya(len(file.stalk("/no/such/file.txt") ~> []))
meow first(path string) string | furball {
  bring file.snoop(path)?
}
nya(first("/no/such/file.txt") ~> err { "handled" })
nya(file.snoop("/no/such/file.txt")?)
nya("not reached")
`
	got := runBinary(t, dialect.Meow, src)
	if got.status != 1 || got.stdout != "none\n0\nhandled\n" || !strings.Contains(got.stderr, "no such file") {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}
