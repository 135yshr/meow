package interpreter

import (
	"io"
	"testing"

	"github.com/135yshr/meow/pkg/checker"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// intOnly is a meow program that does nothing but int arithmetic: the path a
// sized integer must not slow down.
const intOnly = `meow fib(n int) int {
  sniff (n <= 1) { bring n }
  bring fib(n - 1) + fib(n - 2)
}

meow sum_to(n int) int {
  nyan total = curl(tail([0, 1]), 0, paw(a int, x int) { a + x })
  purr i (n) {
    nyan sq = i * i % 7
  }
  bring total
}

nyan a = fib(18)
nyan b = sum_to(20000)
`

// BenchmarkIntOnlyMeow runs intOnly on the interpreter.
func BenchmarkIntOnlyMeow(b *testing.B) {
	prog, errs := parser.New(lexer.New(intOnly, "bench.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		b.Fatal(errs)
	}
	ti, cerrs := checker.New().Check(prog)
	if len(cerrs) > 0 {
		b.Fatal(cerrs)
	}
	for b.Loop() {
		in := New(io.Discard)
		in.SetTypeInfo(ti)
		if err := in.RunSafe(prog); err != nil {
			b.Fatal(err)
		}
	}
}
