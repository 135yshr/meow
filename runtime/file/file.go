package file

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/135yshr/meow/runtime/meowrt"
)

// furball is an Err holding the error, as a Furball with the "Hiss! ... nya~"
// form.
func furball(format string, args ...any) meowrt.Value {
	return meowrt.Err(&meowrt.Furball{Message: fmt.Sprintf("Hiss! "+format+", nya~", args...)})
}

// pathOf reads the path a call was given. A path that is not a string, or is a
// failure nobody handled, is the program's mistake: a defect, not a failure of
// reading the file.
func pathOf(name string, path meowrt.Value) *meowrt.String {
	switch p := path.(type) {
	case *meowrt.String:
		return p
	case *meowrt.Furball:
		meowrt.Defect("Hiss! %s was given an error (it said: %s), nya~", name, p.Msg())
	case nil:
		meowrt.Defect("Hiss! %s expects a String path, got nothing, nya~", name)
	}
	meowrt.Defect("Hiss! %s expects a String path, got %s, nya~", name, path.Type())
	return nil
}

// Snoop reads the entire contents of a file and returns it as a String.
func Snoop(path meowrt.Value) meowrt.Value {
	p := pathOf("snoop", path)
	data, err := os.ReadFile(p.Val)
	if err != nil {
		return furball("%s", err)
	}
	// Strip one trailing line terminator, not every trailing blank line.
	text := string(data)
	if line, ok := strings.CutSuffix(text, "\n"); ok {
		text = strings.TrimSuffix(line, "\r")
	}
	return meowrt.Ok(meowrt.NewString(text))
}

// maxLineBytes is the longest line Stalk accepts.
const maxLineBytes = 1024 * 1024

// Stalk reads a file line by line and returns a List of Strings.
func Stalk(path meowrt.Value) meowrt.Value {
	p := pathOf("stalk", path)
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
	return meowrt.Ok(meowrt.NewList(lines...))
}
