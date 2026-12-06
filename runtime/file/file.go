package file

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"strings"

	"github.com/135yshr/meow/runtime/meowrt"
)

// The failure type of the file module, FileError, is declared for a program that
// imports the module (see pkg/prelude); a failure is built here by the name of
// its variant, as the interpreter and generated code build a program's own.
const sumName = "FileError"

// failed is an Err that holds the FileError of reading or opening path: NotFound
// when there is no such file, PermissionDenied when it may not be read, and
// Failed, with what the system said, for anything else.
func failed(path string, err error) meowrt.Value {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return meowrt.Err(meowrt.NewVariant(sumName, "NotFound", []string{"path"}, meowrt.NewString(path)))
	case errors.Is(err, fs.ErrPermission):
		return meowrt.Err(meowrt.NewVariant(sumName, "PermissionDenied", []string{"path"}, meowrt.NewString(path)))
	}
	message := err.Error()
	var pe *fs.PathError
	if errors.As(err, &pe) {
		message = pe.Err.Error()
	}
	return meowrt.Err(meowrt.NewVariant(sumName, "Failed", []string{"path", "message"}, meowrt.NewString(path), meowrt.NewString(message)))
}

// pathOf reads the path a call was given. A path that is not a string, or is a
// failure nobody handled, is the program's mistake: a defect, not a failure of
// reading the file.
func pathOf(name string, path meowrt.Value) *meowrt.String {
	switch p := path.(type) {
	case *meowrt.String:
		return p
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
		return failed(p.Val, err)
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
		return failed(p.Val, err)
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
			return failed(p.Val, errors.New("a line is longer than 1 MiB"))
		}
		lines = append(lines, meowrt.NewString(text))
	}
	if err := scanner.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return failed(p.Val, errors.New("a line is longer than 1 MiB"))
		}
		return failed(p.Val, err)
	}
	return meowrt.Ok(meowrt.NewList(lines...))
}
