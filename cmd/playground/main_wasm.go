//go:build js && wasm

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"syscall/js"

	"github.com/135yshr/meow/internal/gotable"
	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/interpreter"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
	"github.com/135yshr/meow/pkg/whisker"
)

type result struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
	// Defect is set when the run stopped at a broken contract, which is not an
	// error: the report is the same text a compiled program prints before it
	// ends with status 3.
	Defect bool `json:"defect,omitempty"`
	// Heading names a defect in the dialect's voice, to stand above its report.
	Heading string `json:"heading,omitempty"`
}

// runMeow runs a meow program; the meow playground calls it.
func runMeow(_ js.Value, args []js.Value) any {
	return runIn(dialect.Meow, args)
}

// runWhisker runs a Whisker program; the Whisker playground calls it. Both
// dialects share one WASM build: only the parser and the checker's builtin
// names differ.
func runWhisker(_ js.Value, args []js.Value) any {
	return runIn(dialect.Whisker, args)
}

func parse(d *dialect.Dialect, source string) (*ast.Program, []*parser.ParseError) {
	if d == dialect.Whisker {
		return whisker.Parse(source, "playground.wsk")
	}
	return parser.New(lexer.New(source, "playground.nyan").Tokens()).Parse()
}

func runIn(d *dialect.Dialect, args []js.Value) any {
	if len(args) < 1 {
		b, _ := json.Marshal(result{Error: "no source provided"})
		return string(b)
	}
	source := args[0].String()

	prog, parseErrs := parse(d, source)
	if len(parseErrs) > 0 {
		msgs := make([]string, len(parseErrs))
		for i, e := range parseErrs {
			msgs[i] = d.Say(e.Error())
		}
		b, _ := json.Marshal(result{Error: fmt.Sprintf("Parse error:\n%s", strings.Join(msgs, "\n"))})
		return string(b)
	}

	c := checker.NewWithDialect(d)
	ti, checkErrs := c.Check(prog)
	if len(checkErrs) > 0 {
		msgs := make([]string, len(checkErrs))
		for i, e := range checkErrs {
			msgs[i] = d.Say(e.Error())
		}
		b, _ := json.Marshal(result{Error: fmt.Sprintf("Type error:\n%s", strings.Join(msgs, "\n"))})
		return string(b)
	}

	var buf bytes.Buffer
	interp := interpreter.New(&buf)
	interp.SetTypeInfo(ti)
	interp.SetDialect(d)
	// The Go packages compiled into this build are the ones a program can call.
	interp.SetGoPackages(gotable.Packages)
	// Explicit playground step limit — adjust here if playground limit should differ from default
	interp.SetStepLimit(10_000_000)
	// WASM goroutine stacks are small, so cap recursion to get a catchable
	// "recursion depth exceeded" rather than a crash. This is the interpreter's
	// default too; it is set here so the playground's limit is written down.
	// The interpreter counts nested expressions against this too (a call is worth
	// 32 of them; see depthCallWeight), so the real budget is 320000 units.
	interp.SetDepthLimit(10_000)
	if err := interp.RunSafe(prog); err != nil {
		f := interpreter.Describe(err, d)
		b, _ := json.Marshal(result{Output: buf.String(), Error: f.Message, Defect: f.Defect, Heading: f.Heading})
		return string(b)
	}

	b, _ := json.Marshal(result{Output: buf.String()})
	return string(b)
}

func main() {
	js.Global().Set("runMeow", js.FuncOf(runMeow))
	js.Global().Set("runWhisker", js.FuncOf(runWhisker))
	select {}
}
