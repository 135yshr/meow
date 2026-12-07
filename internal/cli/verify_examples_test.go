package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// The contract example is the one the documents show, so z3 has to prove it:
// abs and clamp hold for every input.
func TestVerifyProvesTheContractExamples(t *testing.T) {
	needZ3(t)
	prev := d
	d = dialect.Meow
	defer func() { d = prev }()
	var out, errOut bytes.Buffer
	code := runVerify([]string{filepath.Join("..", "..", "examples", "contract.nyan")}, &out, &errOut)
	got := out.String()
	if code != 0 || !strings.Contains(got, "proved: abs") || !strings.Contains(got, "proved: clamp") {
		t.Errorf("code %d:\n%s%s", code, got, errOut.String())
	}
}
