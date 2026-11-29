//go:build js && wasm

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"syscall/js"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/interpreter"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

type result struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

func runMeow(_ js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		b, _ := json.Marshal(result{Error: "no source provided"})
		return string(b)
	}
	source := args[0].String()

	l := lexer.New(source, "playground.nyan")
	p := parser.New(l.Tokens())
	prog, parseErrs := p.Parse()
	if len(parseErrs) > 0 {
		msgs := make([]string, len(parseErrs))
		for i, e := range parseErrs {
			msgs[i] = e.Error()
		}
		b, _ := json.Marshal(result{Error: fmt.Sprintf("Parse error:\n%s", strings.Join(msgs, "\n"))})
		return string(b)
	}

	c := checker.New()
	ti, checkErrs := c.Check(prog)
	if len(checkErrs) > 0 {
		msgs := make([]string, len(checkErrs))
		for i, e := range checkErrs {
			msgs[i] = e.Error()
		}
		b, _ := json.Marshal(result{Error: fmt.Sprintf("Type error:\n%s", strings.Join(msgs, "\n"))})
		return string(b)
	}

	var buf bytes.Buffer
	interp := interpreter.New(&buf)
	interp.SetTypeInfo(ti)
	// Explicit playground step limit — adjust here if playground limit should differ from default
	interp.SetStepLimit(10_000_000)
	// WASM goroutine stacks are small, so cap recursion well below the default
	// (250000) to get a catchable "recursion depth exceeded" rather than a crash.
	interp.SetDepthLimit(10_000)
	if err := interp.RunSafe(prog); err != nil {
		b, _ := json.Marshal(result{Output: buf.String(), Error: err.Error()})
		return string(b)
	}

	b, _ := json.Marshal(result{Output: buf.String()})
	return string(b)
}

func main() {
	js.Global().Set("runMeow", js.FuncOf(runMeow))
	select {}
}
