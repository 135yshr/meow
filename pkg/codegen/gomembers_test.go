package codegen_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/ast"
	"github.com/135yshr/meow/pkg/codegen"
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/gopkg"
)

// fakeGoSource answers for packages by import path, and counts the reads.
type fakeGoSource struct {
	names map[string][]string
	errs  map[string]error
	reads map[string]int
}

func newFakeGoSource() *fakeGoSource {
	return &fakeGoSource{
		names: map[string][]string{
			"time":            {"RFC3339", "RFC3339Nano", "RFC1123", "Now", "Date"},
			"encoding/json":   {"HTMLEscape", "Marshal", "Unmarshal"},
			"strings":         {"ToUpper", "ToLower", "Repeat"},
			"net/url":         {"ParseRequestURI", "Parse"},
			"example.com/amb": {"FOo", "FOO"},
		},
		errs:  map[string]error{},
		reads: map[string]int{},
	}
}

func (f *fakeGoSource) Package(path string) (gopkg.Package, error) {
	f.reads[path]++
	if err := f.errs[path]; err != nil {
		return gopkg.Package{}, err
	}
	names, ok := f.names[path]
	if !ok {
		return gopkg.Package{}, fmt.Errorf("cannot read package %s: not in the fake", path)
	}
	return gopkg.Package{Info: gopkg.Info{ImportPath: path}, Exports: names}, nil
}

func generateWhiskerWith(t *testing.T, src string, source gopkg.Source) (string, error) {
	t.Helper()
	prog := parseWhisker(t, src)
	g := codegen.New()
	g.SetDialect(dialect.Whisker)
	g.SetGoPackages(source)
	return g.Generate(prog)
}

func generateMeowWith(t *testing.T, src string, source gopkg.Source) (string, error) {
	t.Helper()
	prog := parseMeow(t, src)
	g := codegen.New()
	g.SetGoPackages(source)
	return g.Generate(prog)
}

func TestWhiskerValueMemberIsLookedUpInThePackage(t *testing.T) {
	out, err := generateWhiskerWith(t, "import go \"time\"\n\nlayout := time.rfc3339\n", newFakeGoSource())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "go_time.RFC3339)") {
		t.Errorf("want go_time.RFC3339:\n%s", out)
	}
}

var _ ast.Node // keep the import used while the file grows
