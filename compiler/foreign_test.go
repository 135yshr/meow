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
		{dialect.Meow, `nya(unwrap_or(to_int("forty"), 0))
nya(unwrap_or(to_int("42"), 0))
nya(to_int(3.7))
nyan rs = lick(["1", "b", "3"], to_int)
nya(unwrap_or(rs[0], -1), unwrap_or(rs[1], -1), unwrap_or(rs[2], -1))
nya(peek(to_float("x")) { Ok(v) => "yes", Err(err) => "no: " + to_string(err) })
`, "0\n42\n3\n1 -1 3\nno: Hiss! Cannot read \"x\" as a Float, nya~\n"},
		{dialect.Whisker, `print(unwrapOr(parseInt("forty"), 0))
print(unwrapOr(parseInt("42"), 0))
print(truncate(3.7))
rs := map(["1", "b", "3"], parseInt)
print(unwrapOr(rs[0], -1), unwrapOr(rs[1], -1), unwrapOr(rs[2], -1))
print(match parseFloat("x") { Ok(v) => "yes", Err(e) => "no: " + toString(e) })
`, "0\n42\n3\n1 -1 3\nno: error: Cannot read \"x\" as a Float\n"},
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
nya(unwrap_or(strconv.atoi("x"), -1))
nya(unwrap_or(strconv.atoi("5"), -1))
nya(peek(strconv.atoi("y")) { Ok(n) => "fine", Err(e) => "failed" })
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
nya(unwrap_or(file.snoop("/no/such/file.txt"), "none"))
nya(len(unwrap_or(file.stalk("/no/such/file.txt"), [])))
pounce meow first(path string) Result[string, furball] {
  nyan text = file.snoop(path)?
  bring Ok(text)
}
nya(peek(first("/no/such/file.txt")) { Ok(t) => t, Err(e) => "handled" })
nya(file.snoop("/no/such/file.txt")?)
nya("not reached")
`
	got := runBinary(t, dialect.Meow, src)
	if got.status != 1 || got.stdout != "none\n0\nhandled\n" || !strings.Contains(got.stderr, "no such file") {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}

// Text spells a number in plain decimal: nan, an infinity, a hexadecimal float
// or digits split by underscores are not numbers, so they are failures to
// handle rather than values that end the program when converted later.
func TestTextThatIsNotAPlainNumberIsAFailure(t *testing.T) {
	src := `nya(unwrap_or(to_float("nan"), -1.0))
nya(unwrap_or(to_float("inf"), -1.0))
nya(unwrap_or(to_float("0x1p-2"), -1.0))
nya(unwrap_or(to_float("1_0"), -1.0))
nya(unwrap_or(to_float("1e3"), -1.0))
nya(unwrap_or(to_float(" 2.5 "), -1.0))
`
	want := "-1\n-1\n-1\n-1\n1000\n2.5\n"
	for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, src)
		if got.status != 0 || got.stdout != want {
			t.Errorf("%s: status %d, stdout %q, want %q (stderr %q)", name, got.status, got.stdout, want, got.stderr)
		}
	}
}

// A call into a Go package or Meow's own `file` made with a value of the wrong
// kind is the program's mistake: a defect, which unwrap_or does not swallow.
func TestAWronglyMadeLibraryCallIsADefect(t *testing.T) {
	for _, src := range []string{
		"nab go \"strings\"\nnya(unwrap_or(strings.to_upper(5), \"swallowed\"))\n",
		"nab \"file\"\nnya(unwrap_or(file.snoop(5), \"swallowed\"))\n",
		"nab \"http\"\nnya(unwrap_or(http.pounce(5), \"swallowed\"))\n",
	} {
		got := runBinary(t, dialect.Meow, src)
		if got.status != 3 || got.stdout != "" {
			t.Errorf("%q: status %d, stdout %q, stderr %q, want status 3", src, got.status, got.stdout, got.stderr)
		}
	}
}
