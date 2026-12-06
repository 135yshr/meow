package parser_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

func parseErrors(src string) []string {
	p := parser.New(lexer.New(src, "test.nyan").Tokens())
	_, errs := p.Parse()
	var out []string
	for _, e := range errs {
		out = append(out, e.Error())
	}
	return out
}

// groom and pose are reserved words that say what replaced them, and the one
// message is the only one: the body is read and dropped.
func TestGroomAndPoseAreRetired(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"groom", "kitty Cat { name: string }\ngroom Cat {\n  meow show() string { bring \"x\" }\n}\nnya(1)", "methods are gone: write a function that takes the value as its first argument, e.g. meow area(s Shape) float, and call it as area(s) or s |=| area"},
		{"pose", "pose Showable {\n  meow show() string\n}\nnya(1)", "interfaces are gone: use a sum type for a closed set of cases, or pass the function itself (a parameter of type paw(T) R)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := parseErrors(tt.src)
			if len(errs) != 1 || !strings.Contains(errs[0], tt.want) {
				t.Fatalf("got %q, want one error containing %q", errs, tt.want)
			}
		})
	}
}

// self was a keyword only for groom; it is a name like any other now.
func TestSelfIsAnOrdinaryName(t *testing.T) {
	if errs := parseErrors("nyan self = 1\nnya(self)"); len(errs) != 0 {
		t.Fatalf("got %q", errs)
	}
}
