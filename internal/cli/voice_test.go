package cli

import (
	"bytes"
	"fmt"
	"io"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// The tool's own messages are in its dialect's voice: whisker says "error:"
// and drops meow's "nya~"; meow keeps its own.
func TestTheToolSpeaksInItsDialectsVoice(t *testing.T) {
	prev := d
	defer func() { d = prev }()
	var buf bytes.Buffer
	w := voiced{func() io.Writer { return &buf }}

	d = dialect.Whisker
	fmt.Fprintln(w, "hello.wsk:1:7: Hiss! undefined variable x, nya~")
	if got := buf.String(); got != "hello.wsk:1:7: error: undefined variable x\n" {
		t.Errorf("whisker said %q", got)
	}

	buf.Reset()
	d = dialect.Meow
	fmt.Fprintln(w, "hello.nyan:1:7: Hiss! undefined variable x, nya~")
	if got := buf.String(); got != "hello.nyan:1:7: Hiss! undefined variable x, nya~\n" {
		t.Errorf("meow said %q", got)
	}
}
