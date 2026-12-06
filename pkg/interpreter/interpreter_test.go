package interpreter

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func runMeow(t *testing.T, source string) string {
	t.Helper()
	l := lexer.New(source, "test.nyan")
	p := parser.New(l.Tokens())
	prog, parseErrs := p.Parse()
	if len(parseErrs) > 0 {
		t.Fatalf("parse errors: %v", parseErrs)
	}

	c := checker.New()
	ti, checkErrs := c.Check(prog)
	if len(checkErrs) > 0 {
		t.Fatalf("checker errors: %v", checkErrs)
	}

	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	if err := interp.RunSafe(prog); err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	return buf.String()
}

// runMeowErr runs source and answers with what it printed and the error it
// ended with, if any.
func runMeowErr(t *testing.T, source string) (string, error) {
	t.Helper()
	prog := parseForTest(t, source)
	c := checker.New()
	ti, checkErrs := c.Check(prog)
	if len(checkErrs) > 0 {
		t.Fatalf("checker errors: %v", checkErrs)
	}
	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	err := interp.RunSafe(prog)
	return buf.String(), err
}

func runMeowError(t *testing.T, source string) string {
	t.Helper()
	l := lexer.New(source, "test.nyan")
	p := parser.New(l.Tokens())
	prog, parseErrs := p.Parse()
	if len(parseErrs) > 0 {
		t.Fatalf("parse errors: %v", parseErrs)
	}

	c := checker.New()
	// Checker errors intentionally ignored — some error tests may have type issues
	ti, _ := c.Check(prog)

	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	err := interp.RunSafe(prog)
	if err == nil {
		t.Fatal("expected error but got none")
	}
	return err.Error()
}

func TestHelloWorld(t *testing.T) {
	got := runMeow(t, `nya("Hello, World!")`)
	if got != "Hello, World!\n" {
		t.Errorf("got %q, want %q", got, "Hello, World!\n")
	}
}

func TestNyaMultipleArgs(t *testing.T) {
	got := runMeow(t, `nya("hello", "world")`)
	if got != "hello world\n" {
		t.Errorf("got %q, want %q", got, "hello world\n")
	}
}

func TestIntLiterals(t *testing.T) {
	got := runMeow(t, `nya(42)`)
	if got != "42\n" {
		t.Errorf("got %q, want %q", got, "42\n")
	}
}

func TestFloatLiterals(t *testing.T) {
	got := runMeow(t, `nya(3.14)`)
	if got != "3.14\n" {
		t.Errorf("got %q, want %q", got, "3.14\n")
	}
}

func TestBoolLiterals(t *testing.T) {
	got := runMeow(t, "nya(yarn)\nnya(hairball)")
	if got != "true\nfalse\n" {
		t.Errorf("got %q", got)
	}
}

func TestUnitLiteral(t *testing.T) {
	got := runMeow(t, `nya(())`)
	if got != "()\n" {
		t.Errorf("got %q, want %q", got, "()\n")
	}
}

func TestVariable(t *testing.T) {
	got := runMeow(t, `
nyan x = 10
nya(x)
`)
	if strings.TrimSpace(got) != "10" {
		t.Errorf("got %q", got)
	}
}

func TestArithmetic(t *testing.T) {
	got := runMeow(t, `
nyan a = 10
nyan b = 3
nya(a + b)
nya(a - b)
nya(a * b)
nya(a / b)
nya(a % b)
`)
	expected := "13\n7\n30\n3\n1\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestComparison(t *testing.T) {
	got := runMeow(t, `
nya(3 < 5)
nya(5 > 3)
nya(3 == 3)
nya(3 != 4)
nya(3 <= 3)
nya(3 >= 3)
`)
	expected := "true\ntrue\ntrue\ntrue\ntrue\ntrue\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestUnaryOps(t *testing.T) {
	got := runMeow(t, `
nya(-5)
nya(!yarn)
nya(!hairball)
`)
	expected := "-5\nfalse\ntrue\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestLogicalShortCircuit(t *testing.T) {
	got := runMeow(t, `
nya(yarn && hairball)
nya(hairball && yarn)
nya(yarn || hairball)
nya(hairball || yarn)
`)
	expected := "false\nfalse\ntrue\ntrue\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestIfStmt(t *testing.T) {
	got := runMeow(t, `
nyan x = 10
sniff (x > 5) {
    nya("big")
} scratch {
    nya("small")
}
`)
	if strings.TrimSpace(got) != "big" {
		t.Errorf("got %q", got)
	}
}

func TestIfElse(t *testing.T) {
	got := runMeow(t, `
nyan x = 2
sniff (x > 5) {
    nya("big")
} scratch {
    nya("small")
}
`)
	if strings.TrimSpace(got) != "small" {
		t.Errorf("got %q", got)
	}
}

func TestFunction(t *testing.T) {
	got := runMeow(t, `
meow add(a int, b int) int {
    bring a + b
}
nya(add(3, 4))
`)
	if strings.TrimSpace(got) != "7" {
		t.Errorf("got %q", got)
	}
}

func TestRecursion(t *testing.T) {
	got := runMeow(t, `
meow factorial(n int) int {
    sniff (n <= 1) {
        bring 1
    }
    bring n * factorial(n - 1)
}
nya(factorial(5))
`)
	if strings.TrimSpace(got) != "120" {
		t.Errorf("got %q", got)
	}
}

func TestFibonacci(t *testing.T) {
	got := runMeow(t, `
meow fib(n int) int {
    sniff (n <= 1) {
        bring n
    }
    bring fib(n - 1) + fib(n - 2)
}
nya(fib(10))
`)
	if strings.TrimSpace(got) != "55" {
		t.Errorf("got %q", got)
	}
}

func TestLambda(t *testing.T) {
	got := runMeow(t, `
nyan double = paw(x int) { x * 2 }
nya(double(5))
`)
	if strings.TrimSpace(got) != "10" {
		t.Errorf("got %q", got)
	}
}

func TestClosure(t *testing.T) {
	got := runMeow(t, `
nyan count = 0
nyan c = paw() { count + 1 }
nya(c())
`)
	if strings.TrimSpace(got) != "1" {
		t.Errorf("got %q", got)
	}
}

func TestList(t *testing.T) {
	got := runMeow(t, `
nyan xs = [1, 2, 3]
nya(xs)
nya(xs[0])
nya(xs[2])
nya(len(xs))
`)
	expected := "[1, 2, 3]\n1\n3\n3\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestListOps(t *testing.T) {
	got := runMeow(t, `
nyan xs = [1, 2, 3, 4, 5]
nyan doubled = lick(xs, paw(x int) { x * 2 })
nya(doubled)
nyan evens = picky(xs, paw(x int) { x % 2 == 0 })
nya(evens)
nyan sum = curl(xs, 0, paw(acc int, x int) { acc + x })
nya(sum)
`)
	expected := "[2, 4, 6, 8, 10]\n[2, 4]\n15\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestHeadTail(t *testing.T) {
	got := runMeow(t, `
nyan xs = [10, 20, 30]
nya(settle(head(xs), 0))
nya(tail(xs))
`)
	expected := "10\n[20, 30]\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestAppendList(t *testing.T) {
	got := runMeow(t, `
nyan xs = [1, 2]
nyan ys = append(xs, 3)
nya(ys)
`)
	if strings.TrimSpace(got) != "[1, 2, 3]" {
		t.Errorf("got %q", got)
	}
}

func TestStringConcat(t *testing.T) {
	got := runMeow(t, `
nyan a = "hello"
nyan b = " world"
nya(a + b)
`)
	if strings.TrimSpace(got) != "hello world" {
		t.Errorf("got %q", got)
	}
}

func TestToIntToFloat(t *testing.T) {
	got := runMeow(t, `
nya(to_int(3.14))
nya(fluff(42))
nya(voice(123))
`)
	expected := "3\n42\n123\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestPipe(t *testing.T) {
	got := runMeow(t, `
nyan xs = [1, 2, 3]
nyan result = xs |=| lick(paw(x int) { x * 10 })
nya(result)
`)
	if strings.TrimSpace(got) != "[10, 20, 30]" {
		t.Errorf("got %q", got)
	}
}

func TestMatch(t *testing.T) {
	got := runMeow(t, `
nyan x = 3
nyan result = peek(x) {
    1 => "one"
    2 => "two"
    3 => "three"
    _ => "other"
}
nya(result)
`)
	if strings.TrimSpace(got) != "three" {
		t.Errorf("got %q", got)
	}
}

func TestMatchRange(t *testing.T) {
	got := runMeow(t, `
nyan x = 15
nyan result = peek(x) {
    1..10 => "small"
    11..20 => "medium"
    _ => "large"
}
nya(result)
`)
	if strings.TrimSpace(got) != "medium" {
		t.Errorf("got %q", got)
	}
}

func TestMatchWildcard(t *testing.T) {
	got := runMeow(t, `
nyan x = 999
nyan result = peek(x) {
    1 => "one"
    _ => "other"
}
nya(result)
`)
	if strings.TrimSpace(got) != "other" {
		t.Errorf("got %q", got)
	}
}

func TestKitty(t *testing.T) {
	got := runMeow(t, `
kitty Nyantyu {
    name: string
    age: int
}
nyan c = Nyantyu("Nyantyu", 3)
nya(c.name)
nya(c.age)
`)
	expected := "Nyantyu\n3\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestCollar(t *testing.T) {
	got := runMeow(t, `
collar UserId = int
nyan id = UserId(42)
nya(id.value)
`)
	if strings.TrimSpace(got) != "42" {
		t.Errorf("got %q", got)
	}
}

func TestGroom(t *testing.T) {
	got := runMeow(t, `
kitty Nyantyu {
    name: string
    age: int
}

groom Nyantyu {
    meow greet() string {
        bring "I am " + self.name
    }
}

nyan c = Nyantyu("Nyantyu", 3)
nya(c.greet())
`)
	if strings.TrimSpace(got) != "I am Nyantyu" {
		t.Errorf("got %q", got)
	}
}

func TestGroomWithParams(t *testing.T) {
	got := runMeow(t, `
kitty Counter {
    val: int
}

groom Counter {
    meow add(n int) int {
        bring self.val + n
    }
}

nyan c = Counter(10)
nya(c.add(5))
`)
	if strings.TrimSpace(got) != "15" {
		t.Errorf("got %q", got)
	}
}

func TestHissError(t *testing.T) {
	errMsg := runMeowError(t, `hiss("something went wrong")?`)
	if !strings.Contains(errMsg, "Hiss!") {
		t.Errorf("expected Hiss! error, got %q", errMsg)
	}
}

func TestFetchUnsupported(t *testing.T) {
	errMsg := runMeowError(t, `nab "file"`)
	if !strings.Contains(errMsg, "not supported") {
		t.Errorf("expected unsupported error, got %q", errMsg)
	}
}

// A Go package is as out of reach here as one of Meow's own, there being no Go
// toolchain in the playground. Whichever was written, the message says so and
// says it back the way the program wrote it.
func TestFetchUnsupportedSaysWhatWasWritten(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{`nab "file"`, `nab "file"`},
		{`nab "file" tag f`, `nab "file" tag f`},
		{`nab go "net/url"`, `nab go "net/url"`},
		{`nab go "net/url" tag u`, `nab go "net/url" tag u`},
		{`nab go "net/url@v1.2.3"`, `nab go "net/url@v1.2.3"`},
		{`nab go "net/url@v1.2.3" tag u`, `nab go "net/url@v1.2.3" tag u`},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			errMsg := runMeowError(t, tt.source)
			if !strings.Contains(errMsg, tt.want) {
				t.Errorf("says %q, want it to name %q", errMsg, tt.want)
			}
			if !strings.Contains(errMsg, "not supported") {
				t.Errorf("says %q, want it to say it is not supported", errMsg)
			}
		})
	}
}

func TestStepLimit(t *testing.T) {
	l := lexer.New(`
meow loop() {
    loop()
}
loop()
`, "test.nyan")
	p := parser.New(l.Tokens())
	prog, _ := p.Parse()

	c := checker.New()
	ti, _ := c.Check(prog)

	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	interp.SetStepLimit(1000)
	err := interp.RunSafe(prog)
	if err == nil {
		t.Fatal("expected step limit error")
	}
	if !strings.Contains(err.Error(), "step limit") {
		t.Errorf("expected step limit error, got %q", err.Error())
	}
}

func TestFizzBuzz(t *testing.T) {
	got := runMeow(t, `
prowl(pace(1, 16), paw(i) {
    sniff (i % 15 == 0) {
        nya("FizzBuzz")
    } scratch {
        sniff (i % 3 == 0) {
            nya("Fizz")
        } scratch {
            sniff (i % 5 == 0) {
                nya("Buzz")
            } scratch {
                nya(i)
            }
        }
    }
})
`)
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 15 {
		t.Fatalf("expected 15 lines, got %d: %q", len(lines), got)
	}
	if lines[0] != "1" {
		t.Errorf("line 1: got %q", lines[0])
	}
	if lines[2] != "Fizz" {
		t.Errorf("line 3: got %q", lines[2])
	}
	if lines[4] != "Buzz" {
		t.Errorf("line 5: got %q", lines[4])
	}
	if lines[14] != "FizzBuzz" {
		t.Errorf("line 15: got %q", lines[14])
	}
}

func TestMapLiteral(t *testing.T) {
	got := runMeow(t, `
nyan m = {"name": "Nyantyu", "color": "white"}
nya(m["name"])
nya(m["color"])
`)
	expected := "Nyantyu\nwhite\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestFirstClassFunction(t *testing.T) {
	got := runMeow(t, `
nyan double = paw(n int) { n * 2 }
nyan result = double(5)
nya(result)
`)
	if strings.TrimSpace(got) != "10" {
		t.Errorf("got %q", got)
	}
}

func TestNestedFunction(t *testing.T) {
	got := runMeow(t, `
meow outer(x int) int {
    meow inner(y int) int {
        bring x + y
    }
    bring inner(10)
}
nya(outer(5))
`)
	if strings.TrimSpace(got) != "15" {
		t.Errorf("got %q", got)
	}
}

func TestPipeChain(t *testing.T) {
	got := runMeow(t, `
nyan xs = [1, 2, 3, 4, 5]
nyan result = xs |=| picky(paw(x int) { x > 2 }) |=| lick(paw(x int) { x * 10 })
nya(result)
`)
	if strings.TrimSpace(got) != "[30, 40, 50]" {
		t.Errorf("got %q", got)
	}
}

// Indexing is shared with the transpiler through meowrt.Index, so the
// interpreter that backs the WASM playground must agree with compiled output.
func TestIndexLiteralSubscript(t *testing.T) {
	got := runMeow(t, `
nyan nums = [10, 20, 30]
nya(nums[0])
nya(nums[2])
nyan i = 1
nya(nums[i])
nya(nums[i + 1])
`)
	expected := "10\n30\n20\n30\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestIndexChained(t *testing.T) {
	got := runMeow(t, `
nyan data = {"items": [1, 2, 3], "inner": {"value": 7}}
nya(data["items"][1])
nya(data["inner"]["value"])
nyan grid = [[1, 2], [3, 4]]
nya(grid[1][0])
`)
	expected := "2\n7\n3\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestIndexMapMissingKey(t *testing.T) {
	err := runMeowExpectingFailure(t, `
nyan m = {"name": "Nyantyu"}
nya(m["collar"])
`)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("got %v, want a defect naming the missing key", err)
	}
}

func TestGetGivesAnOption(t *testing.T) {
	got := runMeow(t, `
nyan m = {"name": "Nyantyu"}
nya(snag(m, "name"))
nya(snag(m, "collar"))
nya(settle(snag(m, "collar"), "none"))
`)
	if want := "caught(Nyantyu)\nmissed\nnone\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnitInEveryPlaceThatHasNoValue(t *testing.T) {
	got := runMeow(t, `
meow quiet() { nyan x = 1 }
nya(quiet())
nya(nya("a"))
nya(sniff (hairball) { nya("never") })
nya(paw() { }())
nya(prowl([1], paw(x) { x }))
nya(() == ())
nya([()])
`)
	if want := "()\na\n()\n()\n()\n()\ntrue\n[()]\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Lambda bodies may be statement blocks, not just single expressions.
func TestLambdaBlockBody(t *testing.T) {
	got := runMeow(t, `
nyan classify = paw(n) { sniff (n > 10) { bring "big" } scratch { bring "small" } }
nya(classify(5))
nya(classify(50))
`)
	if got != "small\nbig\n" {
		t.Errorf("got %q, want %q", got, "small\nbig\n")
	}
}

// A trailing expression statement is the result, the same way the
// single-expression form yields its value.
func TestLambdaBlockTrailingExpr(t *testing.T) {
	got := runMeow(t, `
nyan area = paw(w, h) {
  nyan a = w * h
  a + 1
}
nya(area(3, 4))
`)
	if strings.TrimSpace(got) != "13" {
		t.Errorf("got %q, want %q", got, "13")
	}
}

func TestLambdaSingleExpressionBodyUnchanged(t *testing.T) {
	got := runMeow(t, `
nyan double = paw(x int) { x * 2 }
nya(double(21))
`)
	if strings.TrimSpace(got) != "42" {
		t.Errorf("got %q, want %q", got, "42")
	}
}

// String builtins must behave the same on the interpreter that backs the
// WASM playground as they do in compiled output.
func TestStringBuiltins(t *testing.T) {
	got := runMeow(t, `
nyan s = "hello,world,meow"
nya(whiff(s, "world"))
nya(track(s, "world"))
nya(track(s, "dog"))
nya(shred(s, ","))
nya(tangle(shred(s, ","), " / "))
nya(nibble(s, 0, 5))
nya(nibble(s, -4, 16))
`)
	expected := "true\n6\n-1\n[hello, world, meow]\nhello / world / meow\nhello\nmeow\n"
	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestStringConversionsRoundTrip(t *testing.T) {
	got := runMeow(t, `
nya(voice(to_bytes("hello")))
nya(tangle(to_runes("hello"), ""))
`)
	if got != "hello\nhello\n" {
		t.Errorf("got %q, want %q", got, "hello\nhello\n")
	}
}

// paw() {} has an empty block body, which must yield () rather than being
// mistaken for an expression body.
func TestLambdaEmptyBlockBody(t *testing.T) {
	got := runMeow(t, `
nyan nothing = paw() { }
nya(nothing())
`)
	if got != "()\n" {
		t.Errorf("got %q, want %q", got, "()\n")
	}
}

// A lambda parameter shadows an outer binding of the same name.
func TestLambdaParamShadowsOuter(t *testing.T) {
	got := runMeow(t, `
nyan x = 100
nyan bump = paw(x) { x + 1 }
nya(bump(5))
nya(x)
`)
	if got != "6\n100\n" {
		t.Errorf("got %q, want %q", got, "6\n100\n")
	}
}

// each walks whatever list it is given, whose type the checker may not know:
// the call of a builtin, or a lookup in a basket.
func TestEachOverUntypedListExpressions(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"append", `prowl(append(["a"], "b"), paw(w) { nya(w) })`, "a\nb\n"},
		{"lick", `prowl(lick(["a"], paw(x) { x + x }), paw(w) { nya(w) })`, "aa\n"},
		{"picky", `prowl(picky(["a", "bb"], paw(x) { len(x) > 1 }), paw(w) { nya(w) })`, "bb\n"},
		{"tail", `prowl(tail(["x", "y"]), paw(w) { nya(w) })`, "y\n"},
		{"litter inside a map", `nyan c = {"h": ["p", "q"]}
prowl(c["h"], paw(w) { nya(w) })`, "p\nq\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runMeow(t, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Escapes are decoded by the parser, so both backends see the same string.
func TestStringEscapesAreDecoded(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"newline", `nya("a\nb")`, "a\nb\n"},
		{"tab length", `nya(len("\t"))`, "1\n"},
		{"double quote", `nya("{\"n\": 1}")`, "{\"n\": 1}\n"},
		{"backslash", `nya("C:\\tmp")`, "C:\\tmp\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runMeow(t, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Top-level bindings are visible inside functions. The interpreter has always
// put them in the global environment; the compiler used to make them locals of
// the wrapper that runs the program, so a function could not see them at all.
func TestGlobalBindingsVisibleInFunctions(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"read a global", `nyan limit = 5
meow under(n int) bool { bring n < limit }
nya(under(3))`, "true\n"},
		{"parameter shadows the global", `nyan limit = 5
meow shadow(limit int) int { bring limit }
nya(shadow(99))`, "99\n"},
		{"walk a global litter", `nyan hosts = ["h1", "h2"]
pounce meow show() int {
  prowl(hosts, paw(h) { nya(h) })
  bring len(hosts)
}
nya(show())`, "h1\nh2\n2\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runMeow(t, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Reaching a top-level binding from a function that runs before the binding
// does is a mistake, and both backends have to name it the same way — as a
// binding not there yet, not as an undefined name (#161).
func TestGlobalBindingBeforeItIsBound(t *testing.T) {
	got := runMeowError(t, `meow f() int { bring to_int(limit) }
nya(f())
nyan limit = 5`)
	if !strings.Contains(got, "limit is used before it is bound") {
		t.Errorf("got %q, want it to name the unbound variable", got)
	}
}

// `&&` and `||` take bools and give one. An operand whose type is unknown stays
// boxed rather than being read as the other side's Go type, and what it holds
// is tested when it is used.
func TestLogicalOperandsAreBools(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"comparison on the left of and", `meow either(flag bool) bool {
  nyan m = {"x": "yes"}
  bring m["x"] != "" && flag
}
nya(either(yarn))`, "true\n"},
		{"and gives a bool", `nyan a = yarn
nya(a && hairball)`, "false\n"},
		{"empty string compared on the left of or", `meow fallback(flag bool) bool {
  nyan m = {"x": ""}
  bring m["x"] == "" || flag
}
nya(fallback(yarn))`, "true\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runMeow(t, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Where the checker cannot see what a condition is, the run does not take a
// string, a number or a list for a bool: it is a defect.
func TestAConditionThatIsNotABoolIsADefect(t *testing.T) {
	tests := []struct{ name, src string }{
		{"and", "nyan m = {\"x\": \"yes\"}\nnya(m[\"x\"] && yarn)"},
		{"or", "nyan m = {\"x\": 1}\nnya(m[\"x\"] || yarn)"},
		{"not", "nyan m = {\"x\": 1}\nnya(!m[\"x\"])"},
		{"if", "nyan m = {\"x\": 1}\nsniff (m[\"x\"]) { nya(1) }"},
		{"guard", "nyan m = {\"x\": 1}\nnya(peek(1) { _ sniff (m[\"x\"]) => 1, _ => 2 })"},
		{"right of and", "nyan m = {\"x\": 1}\nnya(yarn && m[\"x\"])"},
		{"judge", "nyan m = {\"x\": 1}\njudge(m[\"x\"])"},
		{"refuse", "nyan m = {\"x\": 1}\nrefuse(m[\"x\"])"},
		{"a requires clause", "nyan m = {\"x\": 1}\nmeow f(n int) int\n  beg m[\"x\"]\n{\n  n\n}\nnya(f(1))"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runMeowErr(t, tt.src)
			if err == nil || !strings.Contains(err.Error(), "condition must be bool, got Int") && !strings.Contains(err.Error(), "condition must be bool, got String") {
				t.Errorf("got %v, want a defect naming the condition", err)
			}
		})
	}
}

// keys lists a basket's keys in sorted order, and the value of each is one
// lookup away. Both backends use the same runtime function, so they agree on
// the order.
func TestBasketKeys(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"keys in sorted order", `nyan m = {"b": 2, "a": 1}
prowl(scent(m), paw(k) { nya(k) })`, "a\nb\n"},
		{"key and value", `nyan m = {"b": 2, "a": 1}
prowl(scent(m), paw(k) { nya(k + "=" + voice(m[k])) })`, "a=1\nb=2\n"},
		{"length", `nya(len({"a": 1, "b": 2}))`, "2\n"},
		{"empty basket", `prowl(scent({}), paw(k) { nya(k) })
nya("done")`, "done\n"},
		{"basket from a call", `meow settings() basket { bring {"x": 1} }
prowl(scent(settings()), paw(k) { nya(k) })`, "x\n"},
		{"nested basket", `nyan t = {"outer": {"inner": "leaf"}}
prowl(scent(t["outer"]), paw(k) { nya(k) })`, "inner\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runMeow(t, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// The text, litter and number helpers, so the playground answers as the
// compiler does.
func TestTextAndListHelpers(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"upper", `nya(upper("cat"))`, "CAT\n"},
		{"lower", `nya(lower("CAT"))`, "cat\n"},
		{"trim", `nya("[" + trim("  cat  ") + "]")`, "[cat]\n"},
		{"replace", `nya(replace("a-b", "-", "+"))`, "a+b\n"},
		{"pad right", `nya("[" + pad("ab", 4) + "]")`, "[ab  ]\n"},
		{"pad left", `nya("[" + pad("ab", 0 - 4) + "]")`, "[  ab]\n"},
		{"pad leaves a wide string whole", `nya(pad("abcdef", 2))`, "abcdef\n"},
		{"sort numbers", `nya(sort([3, 1, 2]))`, "[1, 2, 3]\n"},
		{"sort strings", `nya(sort(["pear", "apple"]))`, "[apple, pear]\n"},
		{"reverse", `nya(reverse([1, 2, 3]))`, "[3, 2, 1]\n"},
		{"round", `nya(round(3.14159, 2))`, "3.14\n"},
		{"round half away from zero", `nya(round(2.5, 0))`, "3\n"},
		{"round leaves an int an int", `nya(round(42, 2))`, "42\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := runMeow(t, tt.src); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// scram ends the run where it was called. The playground has no process to hand
// a status to, so the run simply stops and keeps whatever was printed on the
// way — which is the part a reader of the playground can still use.
func TestScramStopsTheProgram(t *testing.T) {
	got := runMeow(t, `
nya("before")
scram(3)
nya("after")
`)
	if got != "before\n" {
		t.Errorf("got %q, want %q", got, "before\n")
	}
}

func TestScramReportsItsStatus(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{"a status", `scram(3)`, 3},
		{"no argument means success", `scram()`, 0},
		// A run that reached the end on its own succeeded, as a process that
		// ran out of statements does.
		{"never scrammed", `nya("done")`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lexer.New(tt.source, "test.nyan")
			p := parser.New(l.Tokens())
			prog, parseErrs := p.Parse()
			if len(parseErrs) > 0 {
				t.Fatalf("parse errors: %v", parseErrs)
			}
			var buf bytes.Buffer
			interp := New(&buf)
			if err := interp.RunSafe(prog); err != nil {
				t.Fatalf("runtime error: %v", err)
			}
			if got := interp.ExitCode(); got != tt.want {
				t.Errorf("exit code %d, want %d", got, tt.want)
			}
		})
	}
}

// A status no process could report is a misuse of scram, a defect, exactly as
// it is in a compiled program — and nothing ends the way it asked to.
func TestScramRefusesAStatusAProcessCannotReport(t *testing.T) {
	out, err := runMeowErr(t, `
nya("before")
nya(scram(300))
nya("still running")
`)
	if out != "before\n" {
		t.Errorf("printed %q", out)
	}
	if err == nil || !strings.Contains(err.Error(), "scram expects a status of 0 to 255") {
		t.Errorf("err = %v, want the defect", err)
	}
}

// A program asking to end ends, whatever surrounds the call.
func TestScramEndsTheProgram(t *testing.T) {
	l := lexer.New("nya(\"before\")\nnya(scram(3))\nnya(\"after\")\n", "test.nyan")
	prog, parseErrs := parser.New(l.Tokens()).Parse()
	if len(parseErrs) > 0 {
		t.Fatalf("parse errors: %v", parseErrs)
	}
	var buf bytes.Buffer
	interp := New(&buf)
	if err := interp.RunSafe(prog); err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	if buf.String() != "before\n" {
		t.Errorf("got %q, want %q", buf.String(), "before\n")
	}
	if interp.ExitCode() != 3 {
		t.Errorf("exit code %d, want 3", interp.ExitCode())
	}
}

// The playground reports a failure the same way a compiled program does, down
// to the position: the statement where the top-level ? ended the program.
func TestAFailureSaysWhereItHappened(t *testing.T) {
	source := "meow read(s string) landing[float, string] {\n  bring tumbled(\"Cannot read \\\"\" + s + \"\\\" as a Float\")\n}\nnya(\"starting\")\nnya(voice(read(\"not a number\")?))\n"

	err := runMeowExpectingFailure(t, source)

	want := "test.nyan:5:1: Hiss! Cannot read \"not a number\" as a Float"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err.Error(), want)
	}
}

// A failure is not something to print. Printing it would put the message in the
// program's output and let the program run on, where a compiled one stops.
func TestNyaDoesNotPrintAFailure(t *testing.T) {
	source := "meow read(s string) landing[float, string] {\n  bring tumbled(s)\n}\nnya(\"before\")\nnya(read(\"not a number\")?)\nnya(\"after\")\n"

	var buf bytes.Buffer
	prog := parseForTest(t, source)
	interp := New(&buf)
	err := interp.RunSafe(prog)

	if err == nil {
		t.Fatal("expected the program to fail")
	}
	if buf.String() != "before\n" {
		t.Errorf("got %q, want only what ran before the failure", buf.String())
	}
}

// runMeowExpectingFailure runs source and returns the failure it reported.
func runMeowExpectingFailure(t *testing.T, source string) error {
	t.Helper()
	var buf bytes.Buffer
	prog := parseForTest(t, source)
	ti, errs := checker.New().Check(prog)
	if len(errs) > 0 {
		t.Fatalf("checker errors: %v", errs)
	}
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	err := interp.RunSafe(prog)
	if err == nil {
		t.Fatal("expected the program to fail")
	}
	return err
}

// parseForTest parses source, failing the test on any parse error.
func parseForTest(t *testing.T, source string) *ast.Program {
	t.Helper()
	l := lexer.New(source, "test.nyan")
	p := parser.New(l.Tokens())
	prog, parseErrs := p.Parse()
	if len(parseErrs) > 0 {
		t.Fatalf("parse errors: %v", parseErrs)
	}
	return prog
}

// A call that comes back must leave the program where the call was made. It
// used to leave it inside the function it returned from, so a failure later in
// the same statement was blamed on the callee's last line — code that worked.
func TestAFailureAfterACallBlamesTheCaller(t *testing.T) {
	source := "meow ok(n int) int {\n  nyan doubled = n * 2\n  bring doubled\n}\nmeow bad(n int) landing[int, string] {\n  bring tumbled(\"bad\")\n}\nnya(\"starting\")\nnya(voice(ok(1)), voice(bad(1)?))\n"

	err := runMeowExpectingFailure(t, source)

	want := "test.nyan:9:1: Hiss! bad"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err.Error(), want)
	}
}

// A failure inside the call keeps the callee's line: that is where it happened.
func TestAFailureInsideACallBlamesTheCallee(t *testing.T) {
	source := "pounce meow bad(s string) landing[float, string] {\n  nya(\"converting\")\n  bring tumbled(s)\n}\nnya(voice(bad(\"nope\")?))\n"

	err := runMeowExpectingFailure(t, source)

	want := "test.nyan:5:1: Hiss! nope"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err.Error(), want)
	}
}

// A program that will not stop is exactly the one whose reader needs to know
// which line it is going round.
func TestTheStepLimitSaysWhereItGaveUp(t *testing.T) {
	source := "meow forever(n int) int {\n  bring forever(n + 1)\n}\nnya(voice(forever(1)))\n"

	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetStepLimit(1000)
	err := interp.RunSafe(parseForTest(t, source))

	if err == nil {
		t.Fatal("expected the program to give up")
	}
	if !strings.HasPrefix(err.Error(), "test.nyan:2:3: Hiss! step limit exceeded") {
		t.Errorf("got %q, want it to say where it gave up", err.Error())
	}
}

// A member read rather than called is the method bound to what it was reached
// through, which is a function like any other. The playground evaluates the
// same programs the CLI compiles, so it answers this the same way.
func TestAGroomedMethodIsAValueOfItsOwn(t *testing.T) {
	got := runMeow(t, `
kitty Cat { name: string, age: int }
groom Cat {
  meow older(by int) string { bring self.name + " turns " + voice(self.age + by) }
}
nyan tell = paw(c) { bring c.older }
nyan older = tell(Cat("nyan", 3))
nya(older(1))
nya(lick([1, 2], older))
`)
	want := "nyan turns 4\n[nyan turns 4, nyan turns 5]\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Reading a member that is neither a field nor a method says so, rather than
// coming apart.
func TestReadingAMemberThatIsNotThere(t *testing.T) {
	got := runMeowError(t, `
kitty Cat { name: string }
nyan pick = paw(c) { bring c.purr }
nya(pick(Cat("nyan")))
`)
	if !strings.Contains(got, "purr") {
		t.Errorf("says %q, want it to name the member asked for", got)
	}
}

// The playground checks types too, so a method read where the type is known
// has to be allowed there as much as in the compiler.
func TestAGroomedMethodIsAValueWhenTheTypeIsKnown(t *testing.T) {
	got := runMeow(t, `
kitty Cat { name: string, age: int }
groom Cat {
  meow older(by int) string { bring self.name + " turns " + voice(self.age + by) }
}
nyan c = Cat("nyan", 3)
nyan older = c.older
nya(older(1))
nya(2 |=| c.older)
nya(lick([1, 2], c.older))
`)
	want := "nyan turns 4\nnyan turns 5\n[nyan turns 4, nyan turns 5]\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A function named rather than called is the function itself. The playground
// evaluates the same programs the CLI compiles, so it answers this the same
// way.
func TestAFunctionNamedRatherThanCalledIsAValue(t *testing.T) {
	got := runMeow(t, `
meow double(n int) int { bring n * 2 }
nyan f = double
nya(f(21))
nya(3 |=| double)
nya(lick([1, 2, 3], double))
nya(double)
`)
	want := "42\n6\n[2, 4, 6]\n<meow double>\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A name a local has taken over is the local's, even when what it holds is a
// function and so has the same type as the one it shadows.
func TestALocalFunctionValueShadowsATopLevelFunction(t *testing.T) {
	got := runMeow(t, `
meow double(n int) int { bring n * 2 }
meow shadowed() litter {
  nyan double = paw(x) { bring x + 100 }
  bring lick([1, 2], double)
}
nya(shadowed())
nya(lick([1, 2], double))
`)
	want := "[101, 102]\n[2, 4]\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Calling through a name a local took over goes to the local, in the
// playground as in the compiler.
func TestCallingThroughALocalThatShadowsATopLevelFunction(t *testing.T) {
	got := runMeow(t, `
meow double(n int) int { bring n * 2 }
meow shadowed() string {
  nyan double = paw(a, b) { bring a + "/" + b }
  bring double("x", "y")
}
nya(shadowed())
nya(double(21))
`)
	want := "x/y\n42\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// An operation that cannot be done is a defect: nothing catches it, in a typed
// function or an untyped one, and the program ends with status 3 where it
// stands (#255).
func TestAnOperationThatCannotBeDoneIsADefect(t *testing.T) {
	tests := []struct {
		name string
		stmt string
		want string
	}{
		{name: "call", stmt: `boom(["oops"])`, want: "Cannot add String and Int"},
		{name: "pipe", stmt: `["oops"] |=| boom`, want: "Cannot add String and Int"},
		{name: "index", stmt: `[1, 2][9]`, want: "out of range"},
		{name: "arithmetic", stmt: `n / 0`, want: "Division by zero"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog := parseForTest(t, `
meow boom(xs litter) string { bring xs[0] + 1 }
meow caller(n int) int {
  `+tt.stmt+`
  nya("kept going")
  bring n
}
nya(voice(caller(5)))
`)
			var buf bytes.Buffer
			interp := New(&buf)
			err := interp.RunSafe(prog)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want a defect saying %q", err, tt.want)
			}
			if buf.String() != "" {
				t.Errorf("printed %q, want nothing after the defect", buf.String())
			}
			if interp.ExitCode() != 3 {
				t.Errorf("exit code %d, want 3", interp.ExitCode())
			}
		})
	}
}

// runMeowBoth runs a program and hands back both what it printed and how it
// ended. The assertions need each: an assertion that holds must print nothing
// and leave the program running, and one that fails must stop it where it is
// rather than print and carry on.
func runMeowBoth(t *testing.T, source string) (string, error) {
	t.Helper()
	l := lexer.New(source, "test.nyan")
	p := parser.New(l.Tokens())
	prog, parseErrs := p.Parse()
	if len(parseErrs) > 0 {
		t.Fatalf("parse errors: %v", parseErrs)
	}

	c := checker.New()
	ti, checkErrs := c.Check(prog)
	if len(checkErrs) > 0 {
		t.Fatalf("checker errors: %v", checkErrs)
	}

	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	// The run has to finish before the buffer is read: a return statement
	// evaluates its operands left to right, so returning buf.String() beside
	// the call would hand back the buffer as it was before the program ran.
	err := interp.RunSafe(prog)
	return buf.String(), err
}

// --- Assertions: judge, expect, refuse, seed ---

// An assertion that holds is worth no output at all, exactly as it is worth
// none under `meow test`, where only the enclosing test's PASS line is printed.
func TestAnAssertionThatHoldsIsSilent(t *testing.T) {
	got := runMeow(t, `
judge(yarn)
judge(1 + 1 == 2, "math works")
expect(1 + 1, 2)
expect("a" + "b", "ab", "strings join")
refuse(hairball)
refuse(1 == 2, "one is not two")
nya("all good")
`)
	if got != "all good\n" {
		t.Errorf("got %q, want %q", got, "all good\n")
	}
}

// A failed assertion answers with a Furball carrying the same message the
// compiled path's runtime/testing builds, so the playground reports the wording
// `meow test` reports and the program stops there rather than running on.
func TestAnAssertionThatFailsStopsTheProgram(t *testing.T) {
	tests := []struct {
		name string
		call string
		want string
	}{
		{"judge", `judge(hairball)`, "assertion failed: expected true"},
		{"judge with a message", `judge(hairball, "nope")`, "nope"},
		{"expect", `expect(1, 2)`, "expected 2, got 1"},
		{"expect with a message", `expect(1, 2, "counting")`, "counting: expected 2, got 1"},
		{"refuse", `refuse(yarn)`, "assertion failed: expected false"},
		{"refuse with a message", `refuse(yarn, "should not hold")`, "should not hold"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runMeowBoth(t, tt.call+"\nnya(\"unreached\")\n")
			if err == nil {
				t.Fatalf("expected the run to stop, got output %q", out)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %q, want it to contain %q", err.Error(), tt.want)
			}
			if out != "" {
				t.Errorf("printed %q, want nothing", out)
			}
		})
	}
}

// A failed assertion ends the program, or the test it is in; nothing catches
// it. One that holds answers with ().
func TestAFailedAssertionEndsTheRun(t *testing.T) {
	out, err := runMeowErr(t, `
nya(judge(yarn))
nya(judge(hairball, "nope"))
nya("unreachable")
`)
	if out != "()\n" {
		t.Errorf("printed %q", out)
	}
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("err = %v, want the assertion's message", err)
	}
}

// An assertion handed too few arguments says so rather than reaching for one
// that is not there — the same Furball runtime/testing answers with.
func TestAnAssertionNeedsItsArguments(t *testing.T) {
	tests := []struct {
		call string
		want string
	}{
		{`judge()`, "Hiss! judge expects at least 1 argument, nya~"},
		{`expect(1)`, "Hiss! expect expects at least 2 arguments, nya~"},
		{`refuse()`, "Hiss! refuse expects at least 1 argument, nya~"},
	}
	for _, tt := range tests {
		t.Run(tt.call, func(t *testing.T) {
			got := runMeowError(t, tt.call)
			if !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want it to contain %q", got, tt.want)
			}
		})
	}
}

// seed states a fuzz corpus entry. Only `meow test -fuzz` has anything to do
// with one, and the compiled path outside that context answers () and
// carries on, so this does too rather than dying as an undefined name.
func TestSeedIsCatnapOutsideAFuzzRun(t *testing.T) {
	got := runMeow(t, `
seed(1, 2)
seed("abc")
nya(seed(3))
nya("after seed")
`)
	want := "()\nafter seed\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// --- A name piped into rather than called ---

// A builtin named bare as a pipe target is the builtin, the way it is in a call
// position. The compiled path has always read it that way; the interpreter used
// to look the name up as a variable and die on `|=| nya`, which is the form the
// tutorial teaches throughout.
func TestABareBuiltinIsAPipeTarget(t *testing.T) {
	got := runMeow(t, `
nyan nums = [1, 2, 3]
nums |=| lick(paw(x) { bring x * 2 }) |=| nya
"zz" |=| upper |=| nya
[3, 1, 2] |=| sort |=| nya
42 |=| voice |=| nya
[1, 2, 3] |=| len |=| nya
`)
	want := "[2, 4, 6]\nZZ\n[1, 2, 3]\n42\n3\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The same for a function of the program's own, which already worked, and for
// a kitty or collar constructor, which did not.
func TestABareNameOfTheProgramsOwnIsAPipeTarget(t *testing.T) {
	got := runMeow(t, `
kitty Point {
  x: int
}
collar Age = int
meow double(n int) int { bring n * 2 }

nyan p = 5 |=| Point
nyan a = 7 |=| Age
nya(3 |=| double)
nya(p.x)
nya(a.value)
`)
	want := "6\n5\n7\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A binding takes a builtin's name wherever the name is written — read,
// called, or piped into. The builtin used to win the call and the pipe while
// losing the read, so the same name meant two different things in one scope
// (#154). The compiled path answers the same way, from the same record.
func TestABindingTakesABuiltinsNameInEveryPosition(t *testing.T) {
	got := runMeow(t, `
nyan upper = paw(s) { bring s + "!" }
nya(upper("hi"))
nya("hi" |=| upper)
nyan held = upper
nya(held("hi"))
`)
	want := "hi!\nhi!\nhi!\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// And a builtin nothing has bound over is still the builtin.
func TestABuiltinNothingHasBoundOverIsStillTheBuiltin(t *testing.T) {
	got := runMeow(t, `
nya(upper("hi"))
nya("hi" |=| upper)
`)
	want := "HI\nHI\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A binding made inside a body takes the name only there.
func TestABindingTakesTheNameOnlyWhereItIsInScope(t *testing.T) {
	got := runMeow(t, `
meow shout(s string) string {
  nyan upper = paw(x) { bring x + "!" }
  bring upper(s)
}
nya(shout("hi"))
nya(upper("hi"))
`)
	want := "hi!\nHI\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A binding takes a kitty or collar constructor's name too, by the same rule.
func TestABindingTakesAConstructorsName(t *testing.T) {
	got := runMeow(t, `
kitty Point {
  x: int
}
collar Age = int
nyan Point = paw(n) { bring "not the constructor" }
nyan Age = paw(n) { bring "not the constructor either" }
nya(Point(2))
nya(Age(7))
nya(3 |=| Point)
`)
	want := "not the constructor\nnot the constructor either\nnot the constructor\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// And a constructor nothing has bound over still builds its kitty or collar.
func TestAConstructorNothingHasBoundOverStillBuilds(t *testing.T) {
	got := runMeow(t, `
kitty Point {
  x: int
}
collar Age = int
nyan p = Point(2)
nyan a = Age(7)
nyan q = 3 |=| Point
nya(p.x)
nya(a.value)
nya(q.x)
`)
	want := "2\n7\n3\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A name that holds something other than a function says what it found, and
// says it the same way whether it was called or piped into — the wording the
// compiled path uses. A call used to name the name and a pipe used to say only
// "pipe target is not callable"; neither was what a compiled program printed.
func TestANameThatIsNotAFunctionSaysWhatItIs(t *testing.T) {
	tests := []struct {
		name string
		call string
	}{
		{"called", `nya(f(1))`},
		{"piped into", `nya(1 |=| f)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runMeowError(t, "nyan f = 5\n"+tt.call+"\n")
			want := "Hiss! Int is not callable, nya~"
			if !strings.Contains(got, want) {
				t.Errorf("got %q, want it to contain %q", got, want)
			}
		})
	}
}

// --- Drift guard ---

// The checker decides which names a program may use without a nab; this
// package decides what those names do. Nothing in the compiler links the two,
// so a builtin added to one and forgotten in the other type-checks and then
// dies at run time — which is exactly how judge, expect, refuse and seed came
// to be accepted by the checker, compiled by codegen, and undefined here.
//
// Both sides are tables rather than switches so that this comparison is a
// reading of the real thing and not of a third list kept by hand.
func TestTheBuiltinTableAndTheCheckerAgree(t *testing.T) {
	accepted := make(map[string]bool)
	for _, name := range checker.BuiltinNames() {
		accepted[name] = true
	}

	for name := range accepted {
		if _, ok := builtinTable[name]; !ok {
			t.Errorf("the checker accepts %q but the interpreter has no builtin for it: "+
				"a program using it type-checks and then dies in the playground", name)
		}
	}
	for name := range builtinTable {
		if !accepted[name] {
			t.Errorf("the interpreter implements %q but the checker does not accept it: "+
				"a program using it is rejected before it ever runs", name)
		}
	}
}

// Every name the two tables agree on can actually be reached: a call of it
// resolves to the builtin rather than falling through to "undefined function".
// The tables could agree on a name that dispatch never consults.
func TestEveryAcceptedBuiltinIsReachableByName(t *testing.T) {
	interp := New(io.Discard)
	for _, name := range checker.BuiltinNames() {
		if name == "scram" {
			// scram leaves by panicking with the status it was given, so there
			// is nothing to come back and report; that it is in the table is
			// what the test above checks.
			continue
		}
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					// A wrong number of arguments is a fine answer here — it
					// means the name reached its builtin. "undefined function"
					// means it did not.
					if msg, ok := r.(string); ok && strings.Contains(msg, "undefined function") {
						t.Errorf("%s is not reachable: %s", name, msg)
					}
				}
			}()
			if _, ok := interp.dispatchBuiltin(name, nil); !ok {
				t.Errorf("%s is in the builtin table but dispatch does not answer to it", name)
			}
		})
	}
}

// A builtin named rather than called is the builtin itself, so it can be kept,
// piped into, or mapped over a list like any other function value.
func TestABuiltinNamedRatherThanCalledIsAValue(t *testing.T) {
	got := runMeow(t, `
nyan f = upper
nya(f("hi"))
nya(lick(["a", "b"], upper))
nya("meow" |=| upper)
nya(upper)
`)
	want := "HI\n[A, B]\nMEOW\n<meow upper>\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A name a binding took over is the binding's, even though what it holds is a
// function of the same shape as the builtin it shadows. Note this is the value
// position only: a *called* name still reaches the builtin, which is #154.
func TestABindingShadowsABuiltinInValuePosition(t *testing.T) {
	got := runMeow(t, `
meow shadowed() litter {
  nyan upper = paw(s) { bring s + "!" }
  bring lick(["a", "b"], upper)
}
nya(shadowed())
nya(lick(["a", "b"], upper))
`)
	want := "[a!, b!]\n[A, B]\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Called with the wrong number of arguments, a builtin held as a value says so
// the way the builtin says it, rather than falling over as a Go index panic.
func TestABuiltinValueCalledWithTheWrongCountSaysSo(t *testing.T) {
	got := runMeowError(t, `
nyan f = upper
nya(f())
`)
	want := "Hiss! upper requires 1 argument(s), got 0, nya~"
	if !strings.Contains(got, want) {
		t.Errorf("got %q, want it to contain %q", got, want)
	}
}

// The playground checks a program before it interprets one — `runMeow` does
// what `cmd/playground` does — so a builtin called with the wrong number of
// arguments never reaches dispatch at all. It used to: the interpreter counted
// them itself and answered with a Furball, while the CLI handed the same
// program to the Go compiler and got a build failure naming `meow.Lower`
// (#155). One count, reported in one place, is what makes the two agree.
func TestABuiltinCalledWithTheWrongNumberOfArgumentsIsRefusedBeforeRunning(t *testing.T) {
	l := lexer.New(`nya(lower())`, "test.nyan")
	p := parser.New(l.Tokens())
	prog, parseErrs := p.Parse()
	if len(parseErrs) > 0 {
		t.Fatalf("parse errors: %v", parseErrs)
	}

	_, checkErrs := checker.New().Check(prog)
	if len(checkErrs) != 1 {
		t.Fatalf("expected one checker error, got %d: %v", len(checkErrs), checkErrs)
	}
	if got := checkErrs[0].Message; !strings.Contains(got, "lower requires 1 argument(s), got 0") {
		t.Errorf("says %q, want the count the runtime would have said", got)
	}
}

// The wording is not a second reading of what a wrong count means: a builtin
// held as a value answers with the same sentence, from the runtime, when it is
// called through the name holding it.
func TestTheArityWordingIsTheRuntimesOwn(t *testing.T) {
	said := runMeowError(t, `nyan g = lower
nya(g())`)
	if !strings.Contains(said, "lower requires 1 argument(s), got 0") {
		t.Errorf("says %q, want the same sentence the checker says", said)
	}
}

// The golden programs written to pin a rule for the compiled path print the
// same thing here, byte for byte. Each of these rules was a place where the two
// backends disagreed; the fixes are worth nothing if they drift again, and the
// golden file is what the compiled path is held to.
//
// Only the goldens whose programs the interpreter can run belong here: most of
// the corpus reaches for `nab`, a file or a clock, and the playground has none
// of those.
func TestTheseGoldensPrintTheSameUnderTheInterpreter(t *testing.T) {
	for _, name := range []string{
		// A failure is a value of a type the program names, and ? takes the
		// forms the function around it allows.
		"error_types",
		"question",
		// A binding takes a builtin's or a constructor's name wherever it is
		// written (#154).
		"binding_shadows_builtin",
		// judge, expect and refuse work outside `meow test`, and seed's
		// arguments are evaluated (#151).
		"assertions_anywhere",
		// A member read, a call and a subscript follow any operand, and a
		// native-typed one is unboxed inside a typed function (#153).
		"postfix_chains",
		// && and || answer the left operand without evaluating the right one;
		// a Go keyword is a fine name; a peek range takes any bounds.
		"short_circuit",
		"go_keyword_idents",
		"peek_patterns",
		"breed_signatures",
		"typed_div_zero",
		"pose_types",
		"ident_collisions",
		// Function types: paw(int) int on parameters, returns, fields and poses.
		"func_types",
		// A self tail call runs past the depth limit without growing it.
		"tail_calls",
		// sniff is an expression, and a block is worth its last expression.
		"if_expr",
		// A self tail call in the arm of a peek that ends a function is a loop.
		"tail_match",
		// Sum kitties taken apart by peek, with guards and nested patterns.
		"sum_kitty",
		// Result is an ordinary sum, ? binds over the rest of the block.
		"result", "try_question", "unwrap_or_forms",
		// Type parameters are checked and erased: nothing generic at run time.
		"generics",
		// Option and Result are predeclared; Ok and Err take a `T | furball` apart.
		"prelude",
	} {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("..", "..", "testdata", name+".nyan"))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("..", "..", "testdata", name+".golden"))
			if err != nil {
				t.Fatal(err)
			}
			if got := runMeow(t, string(src)); got != string(want) {
				t.Errorf("the interpreter prints\n%s\nthe compiled program prints\n%s", got, want)
			}
		})
	}
}

// A self tail call that is the value of a sniff branch is still a tail call: it
// runs a million turns, more than the depth limit allows calls, without
// growing the stack or the depth.
func TestTailCallInAnIfValueRunsInConstantDepth(t *testing.T) {
	prog := parseForTest(t, `
meow count(n int, acc int) int {
  sniff (n == 0) { acc } scratch { count(n - 1, acc + 1) }
}
nya(count(1000000, 0))
`)
	ti, checkErrs := checker.New().Check(prog)
	if len(checkErrs) > 0 {
		t.Fatalf("checker errors: %v", checkErrs)
	}
	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	interp.SetStepLimit(100_000_000)
	if err := interp.RunSafe(prog); err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	if got := buf.String(); got != "1000000\n" {
		t.Errorf("printed %q", got)
	}
}

// A self tail call that ends an arm of a peek that ends a function is a tail
// call: it runs a million turns, more than the depth limit allows calls,
// without growing the stack or the depth.
func TestTailCallInAPeekArmRunsInConstantDepth(t *testing.T) {
	prog := parseForTest(t, `
meow count(n int, acc int) int {
  peek(n) {
    0 => acc,
    _ => count(n - 1, acc + 1)
  }
}
nya(count(1000000, 0))
`)
	ti, checkErrs := checker.New().Check(prog)
	if len(checkErrs) > 0 {
		t.Fatalf("checker errors: %v", checkErrs)
	}
	var buf bytes.Buffer
	interp := New(&buf)
	interp.SetTypeInfo(ti)
	interp.SetStepLimit(100_000_000)
	if err := interp.RunSafe(prog); err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	if got := buf.String(); got != "1000000\n" {
		t.Errorf("printed %q", got)
	}
}

func TestPreludeOptionFromHeadAndFind(t *testing.T) {
	got := runMeow(t, `
nya(head([5, 6]))
nya(head([]))
nya(stalk([1, 2, 3], paw(x) { x > 1 }))
nya(stalk([1, 2, 3], paw(x) { x > 5 }))
nya(settle(head([]), "none"))
nya(settle(stalk([1, 2, 3], paw(x) { x > 1 }), 0))
nya(peek(head([9])) { caught(x) => x + 1, missed => 0 })
`)
	want := "caught(5)\nmissed\ncaught(2)\nmissed\nnone\n2\n10\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestOkAndErrTakeAResultApart(t *testing.T) {
	got := runMeow(t, `
meow half(n int) landing[int, string] {
  sniff (n % 2 != 0) { bring tumbled("odd") }
  bring landed(n / 2)
}
meow show(r landing[int, string]) string {
  bring peek(r) {
    landed(v) => "ok " + voice(v),
    tumbled(_) => "failed"
  }
}
nya(show(half(8)))
nya(show(half(3)))
nya(settle(half(3), -1))
meow quarter(n int) landing[int, string] {
  nyan h = half(n)?
  bring half(h)
}
nya(show(quarter(12)))
nya(show(quarter(6)))
`)
	want := "ok 4\nfailed\n-1\nok 3\nfailed\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A ? that finds an Err ends a function with it and runs nothing after it; a
// ? that finds an Ok goes on with the value, in the order the program wrote.
func TestATryBindsTheRestOfTheBlock(t *testing.T) {
	got := runMeow(t, `
pounce meow half(n int) landing[int, string] {
  nya("half " + voice(n))
  sniff (n % 2 != 0) { bring tumbled("odd") }
  bring landed(n / 2)
}
pounce meow both(a int, b int) landing[int, string] {
  nyan s = half(a)? + half(b)?
  nya("sum " + voice(s))
  bring landed(s)
}
nya(both(4, 8))
nya(both(3, 8))
nya(both(4, 7))
`)
	want := "half 4\nhalf 8\nsum 6\nlanded(6)\nhalf 3\ntumbled(odd)\nhalf 4\nhalf 7\ntumbled(odd)\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAProgramMayDeclareItsOwnOptionAndResult(t *testing.T) {
	got := runMeow(t, `
kitty Option { Some(value), None }
kitty Result { Ok(value), Err(why) }
meow f(o Option) int { bring peek(o) { Some(x) => x, None => 0 } }
nya(f(Some(3)))
nya(peek(head([4])) { caught(x) => x, missed => 0 })
nya(peek(Ok(1)) { Ok(x) => x, Err(w) => 0 })
`)
	if want := "3\n4\n1\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnOptionQuestionMarkAtTheTopEndsTheProgram(t *testing.T) {
	// A None ends the program the way an Err does: nothing after it runs.
	got, err := runMeowErr(t, `nya("before")
nya(head([])?)
nya("after")
`)
	if err == nil {
		t.Fatalf("the program went on: %q", got)
	}
	if got != "before\n" {
		t.Errorf("printed %q before ending, want only the first line", got)
	}
}
