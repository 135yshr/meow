package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/135yshr/meow/compiler"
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

// A file the compiler could not read is named as it is, even when its name
// holds what looks like one of meow's markers: the message is voiced before
// the name goes in.
func TestAFileNameIsNotTakenForAMarker(t *testing.T) {
	prev := d
	defer func() { d = prev }()
	var buf bytes.Buffer
	w := voiced{func() io.Writer { return &buf }}
	cause := errors.New("open x, nya~: y.wsk: no such file or directory")

	d = dialect.Whisker
	report(w, &compiler.ReadError{Path: "x, nya~: y.wsk", Err: cause})
	if got, want := buf.String(), "error: Cannot read x, nya~: y.wsk: open x, nya~: y.wsk: no such file or directory\n"; got != want {
		t.Errorf("whisker said %q, want %q", got, want)
	}

	// A message the tool writes itself takes the name in the same way.
	buf.Reset()
	sayf(w, "Hiss! %s is a %s file; %s reads %s files, nya~\n", "a, nya~: b.nyan", "meow", "whisker", ".wsk")
	if got, want := buf.String(), "error: a, nya~: b.nyan is a meow file; whisker reads .wsk files\n"; got != want {
		t.Errorf("whisker said %q, want %q", got, want)
	}

	buf.Reset()
	d = dialect.Meow
	report(w, &compiler.ReadError{Path: "x, nya~: y.nyan", Err: cause})
	if got, want := buf.String(), "Hiss! Cannot read x, nya~: y.nyan, nya~: open x, nya~: y.wsk: no such file or directory\n"; got != want {
		t.Errorf("meow said %q, want %q", got, want)
	}
}
