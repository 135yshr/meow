package codegen_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/codegen"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/parser"
)

// A parameter named like a `nab go` package made `url.hostname()` a call into
// the package, and the build failed on a generated name. It is refused where
// the parameter is, with the way out.
func TestAParameterNamedLikeAGoPackageIsRefused(t *testing.T) {
	tests := map[string]string{
		"a function": "nab go \"net/url\"\nmeow host_of(url basket) string {\n  bring url.hostname()\n}\n",
		"a lambda":   "nab go \"net/url\"\nnyan f = paw(url) { url.hostname() }\n",
	}
	for name, src := range tests {
		t.Run(name, func(t *testing.T) {
			prog, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
			if len(errs) > 0 {
				t.Fatalf("parse: %v", errs)
			}
			_, err := codegen.New().Generate(prog)
			if err == nil || !strings.Contains(err.Error(), "shadows imported package") {
				t.Errorf("got %v, want a shadowing error", err)
			}
		})
	}

	// Tagged, the package is out of the way.
	src := "nab go \"net/url\" tag u\nmeow host_of(url basket) string {\n  bring url.hostname()\n}\n"
	prog, errs := parser.New(lexer.New(src, "t.nyan").Tokens()).Parse()
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	if _, err := codegen.New().Generate(prog); err != nil {
		t.Errorf("tagged import was refused: %v", err)
	}
}
