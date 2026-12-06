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
		{dialect.Meow, `nya(settle(chew_int("forty"), 0))
nya(settle(chew_int("42"), 0))
nya(clip(3.7))
nyan rs = lick(["1", "b", "3"], chew_int)
nya(settle(rs[0], -1), settle(rs[1], -1), settle(rs[2], -1))
nya(peek(fluff("x")) { caught(v) => "yes", missed => "no" })
`, "0\n42\n3\n1 -1 3\nno\n"},
		{dialect.Whisker, `print(unwrapOr(parseInt("forty"), 0))
print(unwrapOr(parseInt("42"), 0))
print(truncate(3.7))
rs := map(["1", "b", "3"], parseInt)
print(unwrapOr(rs[0], -1), unwrapOr(rs[1], -1), unwrapOr(rs[2], -1))
print(match parseFloat("x") { Some(v) => "yes", None => "no" })
`, "0\n42\n3\n1 -1 3\nno\n"},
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
		{dialect.Meow, "nya(shred(42, \",\"))\n", "shred"},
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
nya(settle(strconv.atoi("x"), -1))
nya(settle(strconv.atoi("5"), -1))
nya(peek(strconv.atoi("y")) { landed(n) => "fine", tumbled(e) => "failed" })
`
	got := runBinary(t, dialect.Meow, src)
	if got.status != 0 || got.stdout != "-1\n5\nfailed\n" {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
	// Unhandled and used as a value, it is a defect rather than a quiet wrong
	// answer. Written straight, the checker refuses it now that it knows the
	// call gives a landing, so it goes through a value of no known type (a
	// basket's entry), which is what the runtime defect is still for.
	got = runBinary(t, dialect.Meow, "nab go \"strconv\"\nnyan r = {\"v\": strconv.atoi(\"x\")}[\"v\"]\nnya(r + 1)\n")
	if got.status != 3 {
		t.Errorf("used unhandled: status %d, stderr %q, want 3", got.status, got.stderr)
	}
}

// Reading a file is a result: a file that is not there is a failure to handle,
// and a file that is there gives its text, since a []byte from Go is the string
// it spells. A String goes where Go wants a []byte. The playground has no Go,
// so this is the compiled program only.
func TestReadingAFileIsAResult(t *testing.T) {
	src := `nab go "os"
nya(settle(os.read_file("/no/such/file.txt"), "none"))
pounce meow first(path string) landing[string, string] {
  nyan text = os.read_file(path)?
  bring landed(text)
}
nya(peek(first("/no/such/file.txt")) { landed(t) => t, tumbled(e) => "handled" })
nyan path = os.temp_dir() + "/meow_compiler_test_file.txt"
nya(os.write_file(path, "nya", 420))
nya(os.read_file(path))
nya(os.remove(path))
nya(os.read_file("/no/such/file.txt")?)
nya("not reached")
`
	got := runBinary(t, dialect.Meow, src)
	if got.status != 1 || got.stdout != "none\nhandled\nlanded(())\nlanded(nya)\nlanded(())\n" || !strings.Contains(got.stderr, "no such file") {
		t.Errorf("status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
}

// Text spells a number in plain decimal: nan, an infinity, a hexadecimal float
// or digits split by underscores are not numbers, so they are failures to
// handle rather than values that end the program when converted later.
func TestTextThatIsNotAPlainNumberIsAFailure(t *testing.T) {
	src := `nya(settle(fluff("nan"), -1.0))
nya(settle(fluff("inf"), -1.0))
nya(settle(fluff("0x1p-2"), -1.0))
nya(settle(fluff("1_0"), -1.0))
nya(settle(fluff("1e3"), -1.0))
nya(settle(fluff(" 2.5 "), -1.0))
`
	want := "-1\n-1\n-1\n-1\n1000\n2.5\n"
	for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, src)
		if got.status != 0 || got.stdout != want {
			t.Errorf("%s: status %d, stdout %q, want %q (stderr %q)", name, got.status, got.stdout, want, got.stderr)
		}
	}
}

// A call into a Go package made with a value of the wrong
// kind is the program's mistake: a defect, which unwrap_or does not swallow.
func TestAWronglyMadeLibraryCallIsADefect(t *testing.T) {
	for _, src := range []string{
		// The argument goes through a value of no known type (a basket entry):
		// written as 5 the checker refuses the call before it is built.
		"nab go \"strings\"\nnya(strings.to_upper({\"v\": 5}[\"v\"]))\n",
		"nab go \"os\"\nnya(settle(os.read_file({\"v\": 5}[\"v\"]), \"swallowed\"))\n",
	} {
		got := runBinary(t, dialect.Meow, src)
		if got.status != 3 || got.stdout != "" {
			t.Errorf("%q: status %d, stdout %q, stderr %q, want status 3", src, got.status, got.stdout, got.stderr)
		}
	}
}

// A tuple reaches a Go function as the slice or array it asks for, and an
// element that does not fit says so.
func TestATupleReachesAGoSliceOrArray(t *testing.T) {
	got := runBinary(t, dialect.Meow, "nab go \"encoding/json\"\nnya(settle(json.marshal((1, \"a\")), \"x\"))\n")
	if got.status != 0 || got.stdout != "[1,\"a\"]\n" {
		t.Errorf("json: status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
	got = runBinary(t, dialect.Meow, "nab go \"net/netip\"\nnya(netip.addr_from4((127, 0, 0, 1)).string())\n")
	if got.status != 0 || got.stdout != "127.0.0.1\n" {
		t.Errorf("netip ok: status %d, stdout %q, stderr %q", got.status, got.stdout, got.stderr)
	}
	got = runBinary(t, dialect.Meow, "nab go \"net/netip\"\nnya(netip.addr_from4((300, 0, 0, 1)).string())\n")
	if got.status != 3 || !strings.Contains(got.stderr, "does not fit in a uint8") {
		t.Errorf("netip 300: status %d, stderr %q", got.status, got.stderr)
	}
	got = runBinary(t, dialect.Meow, "nab go \"net/netip\"\nnya(netip.addr_from4((1, 2, 3)).string())\n")
	if got.status != 3 || !strings.Contains(got.stderr, "cannot read a tuple of 3 as a [4]uint8") {
		t.Errorf("netip 3: status %d, stderr %q", got.status, got.stderr)
	}
}
