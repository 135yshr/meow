package compiler_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/compiler"
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/interpreter"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

// A broken contract is a defect: nothing in the language catches it, and the
// program ends with the report and status 3 (#240). These tests run a program
// both ways, as a binary and as the playground interpreter, and hold the two to
// the same report.

type defectOutcome struct {
	stdout, stderr string
	status         int
}

func fileFor(d *dialect.Dialect) string { return "prog" + d.Ext }

func parseFor(t *testing.T, d *dialect.Dialect, src string) *ast.Program {
	t.Helper()
	var prog *ast.Program
	var errs []*parser.ParseError
	if d == dialect.Whisker {
		prog, errs = whisker.Parse(src, fileFor(d))
	} else {
		prog, errs = parser.New(lexer.New(src, fileFor(d)).Tokens()).Parse()
	}
	if len(errs) > 0 {
		t.Fatalf("parse errors: %v", errs)
	}
	return prog
}

// runBinary builds src and runs it, giving what it printed, what it reported
// from the file name on, and the status it ended with.
func runBinary(t *testing.T, d *dialect.Dialect, src string) defectOutcome {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, fileFor(d))
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "prog")
	c := compiler.New(nil)
	c.SetDialect(d)
	if err := c.Build(path, bin); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(bin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	out := defectOutcome{stdout: stdout.String()}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		out.status = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	out.stderr = strings.TrimSpace(strings.ReplaceAll(stderr.String(), dir+string(filepath.Separator), ""))
	return out
}

// runInterp runs src the way the playground does.
func runInterp(t *testing.T, d *dialect.Dialect, src string) defectOutcome {
	t.Helper()
	prog := parseFor(t, d, src)
	ti, errs := checker.NewWithDialect(d).Check(prog)
	if len(errs) > 0 {
		t.Fatalf("checker errors: %v", errs)
	}
	var stdout bytes.Buffer
	in := interpreter.New(&stdout)
	in.SetTypeInfo(ti)
	in.SetDialect(d)
	err := in.RunSafe(prog)
	out := defectOutcome{stdout: stdout.String(), status: in.ExitCode()}
	if err != nil {
		out.stderr = err.Error()
		if _, isDefect := errors.AsType[*interpreter.ViolationError](err); !isDefect {
			out.status = 1
		}
	}
	return out
}

func TestABrokenContractEndsTheProgramWithStatus3(t *testing.T) {
	const clampMeow = `meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  bring x
}
`
	const clampWhisker = `fn clamp(x int, lo int, hi int) int
  requires lo <= hi
{
  return x
}
`
	tests := []struct {
		name   string
		d      *dialect.Dialect
		src    string
		stdout string
		stderr string
	}{
		{"~> a default", dialect.Meow, clampMeow + "nya(\"before\")\nnya(clamp(1, 5, 2) ~> 0)\nnya(\"after\")\n",
			"before\n",
			"prog.nyan:7:5: Yowl! clamp's beg was ignored: lo <= hi, nya~\n  lo = 5\n  hi = 2"},
		{"~> a handler", dialect.Meow, clampMeow + "nya(clamp(1, 5, 2) ~> err { 0 })\n",
			"",
			"prog.nyan:6:5: Yowl! clamp's beg was ignored: lo <= hi, nya~\n  lo = 5\n  hi = 2"},
		{"catch a default", dialect.Whisker, clampWhisker + "print(\"before\")\nprint(clamp(1, 5, 2) catch 0)\nprint(\"after\")\n",
			"before\n",
			"prog.wsk:7:7: contract violated: clamp requires lo <= hi\n  lo = 5\n  hi = 2"},
		{"catch a handler", dialect.Whisker, clampWhisker + "print(clamp(1, 5, 2) catch err { 0 })\n",
			"",
			"prog.wsk:6:7: contract violated: clamp requires lo <= hi\n  lo = 5\n  hi = 2"},
		{"a vow is the function's", dialect.Meow, "meow abs(x int) int\n  vow prey >= 0\n{\n  bring x\n}\nnya(abs(0 - 3) ~> 0)\n",
			"",
			"prog.nyan:1:1: Yowl! abs broke its vow: prey >= 0, nya~\n  prey = -3"},
		{"an ensures is the function's", dialect.Whisker, "fn abs(x int) int\n  ensures result >= 0\n{\n  return x\n}\nprint(abs(-3) catch 0)\n",
			"",
			"prog.wsk:1:1: contract violated: abs ensures result >= 0\n  result = -3"},
		{"whisker clause builtins", dialect.Whisker, "fn f(xs list) int\n  requires len(filter(xs, fn(x) { x > 0 })) > 1\n{\n  return 1\n}\nprint(f([1]))\n",
			"",
			"prog.wsk:6:7: contract violated: f requires len(filter(xs, …)) > 1\n  xs = [1]"},
		{"a boxed function", dialect.Meow, "meow first(xs litter) int\n  beg len(xs) > 0\n{\n  bring head(xs)\n}\nnya(first([]) ~> 0)\n",
			"",
			"prog.nyan:6:5: Yowl! first's beg was ignored: len(xs) > 0, nya~\n  xs = []"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
				got := run(t, tt.d, tt.src)
				if got.status != 3 {
					t.Errorf("%s: status %d, want 3", name, got.status)
				}
				if got.stdout != tt.stdout {
					t.Errorf("%s: stdout %q, want %q", name, got.stdout, tt.stdout)
				}
				if got.stderr != tt.stderr {
					t.Errorf("%s: stderr:\n%s\nwant:\n%s", name, got.stderr, tt.stderr)
				}
			}
		})
	}
}

// Status 1 stays the status of a failure `?` passed to the top of the program;
// an operation that cannot be done is a defect, and ends with status 3.
func TestAnUnhandledErrorStillEndsWithStatus1(t *testing.T) {
	for _, tt := range []struct {
		d      *dialect.Dialect
		src    string
		status int
	}{
		{dialect.Meow, "meow f() int | furball {\n  bring hiss(\"nope\")\n}\nnya(f()?)\n", 1},
		{dialect.Whisker, "fn f() int | error {\n  return err(\"nope\")\n}\nprint(f()?)\n", 1},
		{dialect.Meow, "nya(1 / 0)\n", 3},
		{dialect.Whisker, "print(1 / 0)\n", 3},
	} {
		got := runBinary(t, tt.d, tt.src)
		if got.status != tt.status {
			t.Errorf("%s %q: status %d, want %d (stderr %q)", tt.d.Name, tt.src, got.status, tt.status, got.stderr)
		}
	}
}

// A returned error is caught; a defect and a failed assertion are not.
func TestErrorsAreStillCaught(t *testing.T) {
	for _, tt := range []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, "meow z() int | furball {\n  bring hiss(\"zero\")\n}\nnya(z() ~> \"zero\")\nnya(z() ~> err { err })\n",
			"zero\nHiss! zero\n"},
		{dialect.Whisker, "fn z() int | error {\n  return err(\"zero\")\n}\nprint(z() catch \"zero\")\n",
			"zero\n"},
	} {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if got.status != 0 || got.stdout != tt.want {
				t.Errorf("%s %s: status %d, stdout %q, want %q (stderr %q)", tt.d.Name, name, got.status, got.stdout, tt.want, got.stderr)
			}
		}
	}
}

// betray and assert_violates are how a program looks at a defect: they pass when
// the function breaks a contract and read as the five fields of the report.
func TestBetrayReadsTheReport(t *testing.T) {
	const meowSrc = `meow clamp(x int, lo int, hi int) int
  beg lo <= hi
{
  bring x
}
nyan v = betray(paw() { clamp(1, 5, 2) })
nya(v.kind)
nya(v.function)
nya(v.clause)
nya(v.values)
nya(v.position)
nya(betray(paw() { clamp(1, 5, 2) }).values["lo"])
`
	const whiskerSrc = `fn clamp(x int, lo int, hi int) int
  requires lo <= hi
{
  return x
}
v := assert_violates(fn() { clamp(1, 5, 2) })
print(v.kind)
print(v.function)
print(v.clause)
print(v.values)
print(v.position)
print(assert_violates(fn() { clamp(1, 5, 2) }).values["lo"])
`
	for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
		got := run(t, dialect.Meow, meowSrc)
		if want := "beg\nclamp\nlo <= hi\n{hi: 2, lo: 5}\nprog.nyan:6:25\n5\n"; got.status != 0 || got.stdout != want {
			t.Errorf("meow %s: status %d stdout %q, want %q (stderr %q)", name, got.status, got.stdout, want, got.stderr)
		}
		got = run(t, dialect.Whisker, whiskerSrc)
		if want := "requires\nclamp\nlo <= hi\n{hi: 2, lo: 5}\nprog.wsk:6:29\n5\n"; got.status != 0 || got.stdout != want {
			t.Errorf("whisker %s: status %d stdout %q, want %q (stderr %q)", name, got.status, got.stdout, want, got.stderr)
		}
	}
}

func TestBetrayFailsWhenNothingIsBroken(t *testing.T) {
	const meowOK = "meow clamp(x int, lo int, hi int) int\n  beg lo <= hi\n{\n  bring x\n}\nbetray(paw() { clamp(5, 0, 10) })\nnya(\"unreachable\")\n"
	const whiskerOK = "fn clamp(x int, lo int, hi int) int\n  requires lo <= hi\n{\n  return x\n}\nassert_violates(fn() { clamp(5, 0, 10) })\nprint(\"unreachable\")\n"
	const meowErr = "meow z() int | furball {\n  bring hiss(\"Division by zero\")\n}\nbetray(paw() { z() })\nnya(\"unreachable\")\n"
	const whiskerErr = "fn z() int | error {\n  return err(\"Division by zero\")\n}\nassert_violates(fn() { z() })\nprint(\"unreachable\")\n"
	for _, tt := range []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, meowOK, "betray expected the function to break a contract, but it ran to the end"},
		{dialect.Whisker, whiskerOK, "assert_violates expected the function to break a contract, but it ran to the end"},
		{dialect.Meow, meowErr, "betray expected the function to break a contract, but it failed with an error"},
		{dialect.Whisker, whiskerErr, "assert_violates expected the function to break a contract, but it failed with an error"},
	} {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if got.status != 1 || !strings.Contains(got.stderr, tt.want) || strings.Contains(got.stdout, "unreachable") {
				t.Errorf("%s %s: status %d stdout %q stderr %q, want status 1 and %q", tt.d.Name, name, got.status, got.stdout, got.stderr, tt.want)
			}
		}
	}
}

// What betray quotes of an error is its message without the opener and closer
// it was said with, so the failure reads once, in the program's voice.
func TestBetrayFailureNamesTheErrorOnce(t *testing.T) {
	for _, tt := range []struct {
		d    *dialect.Dialect
		src  string
		want string
	}{
		{dialect.Meow, "meow z() int | furball {\n  bring hiss(\"Division by zero\")\n}\nbetray(paw() { z() })\n",
			"prog.nyan:4:1: Hiss! betray expected the function to break a contract, but it failed with an error: Division by zero, nya~"},
		{dialect.Whisker, "fn z() int | error {\n  return err(\"Division by zero\")\n}\nassert_violates(fn() { z() })\n",
			"prog.wsk:4:1: error: assert_violates expected the function to break a contract, but it failed with an error: Division by zero"},
	} {
		for name, run := range map[string]func(*testing.T, *dialect.Dialect, string) defectOutcome{"compiled": runBinary, "interpreted": runInterp} {
			got := run(t, tt.d, tt.src)
			if said := tt.d.Say(got.stderr); said != tt.want {
				t.Errorf("%s %s: stderr %q, want %q", tt.d.Name, name, said, tt.want)
			}
		}
	}
}
