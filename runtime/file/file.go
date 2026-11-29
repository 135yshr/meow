package file

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/135yshr/meow/runtime/meowrt"
)

// furball wraps an error as a Meow Furball value with the "Hiss! ... nya~" form.
func furball(format string, args ...any) meowrt.Value {
	return &meowrt.Furball{Message: fmt.Sprintf("Hiss! "+format+", nya~", args...)}
}

// Snoop reads the entire contents of a file and returns it as a String.
func Snoop(path meowrt.Value) meowrt.Value {
	if f, ok := path.(*meowrt.Furball); ok {
		return f
	}
	p, ok := path.(*meowrt.String)
	if !ok {
		return furball("snoop expects a String path, got %s", path.Type())
	}
	data, err := os.ReadFile(p.Val)
	if err != nil {
		return furball("%s", err)
	}
	// Strip one trailing line terminator, not every trailing blank line.
	text := string(data)
	if strings.HasSuffix(text, "\n") {
		text = strings.TrimSuffix(text, "\n")
		text = strings.TrimSuffix(text, "\r")
	}
	return meowrt.NewString(text)
}

// maxLineBytes is the longest line Stalk accepts.
const maxLineBytes = 1024 * 1024

// Stalk reads a file line by line and returns a List of Strings.
func Stalk(path meowrt.Value) meowrt.Value {
	if f, ok := path.(*meowrt.Furball); ok {
		return f
	}
	p, ok := path.(*meowrt.String)
	if !ok {
		return furball("stalk expects a String path, got %s", path.Type())
	}
	f, err := os.Open(p.Val)
	if err != nil {
		return furball("%s", err)
	}
	defer f.Close()

	var lines []meowrt.Value
	scanner := bufio.NewScanner(f)
	// A line may be up to 1 MiB long; the buffer also has to hold its newline
	// (and a CR before it), or a line of exactly 1 MiB is refused.
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes+2)
	for scanner.Scan() {
		text := scanner.Text()
		if len(text) > maxLineBytes {
			return furball("stalk %s: a line is longer than 1 MiB", p.Val)
		}
		lines = append(lines, meowrt.NewString(text))
	}
	if err := scanner.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return furball("stalk %s: a line is longer than 1 MiB", p.Val)
		}
		return furball("%s", err)
	}
	return meowrt.NewList(lines...)
}
