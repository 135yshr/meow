package leanexport_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/leanexport"
)

// A function that may fail is not pure, so it is skipped, and it does not stop
// the pure functions beside it from being written (#239).
func TestAFunctionThatMayFailIsSkippedNotFatal(t *testing.T) {
	for name, src := range map[string]string{
		"whisker": "fn parse(s String) Result[Int, String] {\n  if s == \"\" { return Err(\"empty\") }\n  return Ok(1)\n}\nfn add(a Int, b Int) Int { a + b }\n",
		"meow":    "meow parse(s string) landing[int, string] {\n  sniff (s == \"\") { bring tumbled(\"empty\") }\n  bring landed(1)\n}\nmeow add(a int, b int) int {\n  bring a + b\n}\n",
	} {
		r := export(t, src, leanexport.Options{})
		if !strings.Contains(r.Source, "def add") {
			t.Errorf("%s: got:\n%s", name, r.Source)
		}
		if strings.Contains(r.Source, "parse") {
			t.Errorf("%s: parse should be skipped, got:\n%s", name, r.Source)
		}
	}
}
