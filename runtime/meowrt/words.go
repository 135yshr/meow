package meowrt

import (
	"fmt"
	"strings"
)

// words maps a word the runtime's messages use — meow's: a builtin's
// canonical name such as lick, a type name such as Furball — to the word of
// the dialect the program was written in. Nil, the default, is meow.
//
// A compiled Whisker program installs Whisker's words from an init function
// the compiler writes beside the generated code; the interpreter installs them
// before it runs a program. A program has one dialect, so the table is set
// once, before anything reads it.
var words map[string]string

// UseWords sets the words runtime messages use in place of meow's. Nil goes
// back to meow's own.
func UseWords(m map[string]string) {
	words = m
}

// Word is the program's dialect's word for what meow calls w.
func Word(w string) string {
	if t, ok := words[w]; ok {
		return t
	}
	return w
}

// Say is msg in the program's dialect's voice. meow's messages open with
// "Hiss!" and close with "nya~"; a dialect with words of its own for those two
// says them instead.
func Say(msg string) string {
	return Revoice(msg, words)
}

// sayRaised is Say for a message the program raised itself (fail): only the
// "Hiss!" the runtime put in front of it is the runtime's, and everything after
// it is the program's own text, kept as it was written.
func sayRaised(msg string) string {
	hiss, ok := words["Hiss!"]
	if !ok || hiss == "Hiss!" {
		return msg
	}
	first, rest, more := strings.Cut(msg, "\n")
	first = revoiceHiss(first, hiss)
	if more {
		return first + "\n" + rest
	}
	return first
}

// Raised is what Propagate panics with for a Furball the program raised itself
// (fail). Its Error is the message exactly as it was raised, so whatever reads
// a panic as text reads the same as before; SayPanic tells it apart, so that
// only the runtime's "Hiss!" in front of it is voiced.
type Raised struct {
	Message string
	// Payload is the value a structured error carries; see Furball.Payload.
	Payload Value
}

func (r Raised) Error() string { return r.Msg() }

// Msg is the message, written from the carried value when there is no text yet;
// see Furball.Msg.
func (r Raised) Msg() string {
	if r.Message == "" && r.Payload != nil {
		return structuredMessage(r.Payload)
	}
	return r.Message
}

// Raise is what a typed function panics with for fail(args...): the message
// hiss gives, marked as the program's own.
func Raise(args ...Value) Raised {
	f := Hiss(args...).(*Furball)
	return f.AsRaised()
}

// SayPanic is a recovered panic, r, as a message in the program's voice.
func SayPanic(r any) string {
	if v, ok := r.(*Violation); ok {
		return v.Report()
	}
	if raised, ok := r.(Raised); ok {
		return sayRaised(raised.Msg())
	}
	return Say(fmt.Sprint(r))
}

// Revoice is msg in the voice the table gives: its word for the "Hiss!" that
// opens a message, and its word for the "nya~" that closes one. Only those two
// markers change, where meow's messages put them, line by line:
//
//   - "Hiss!" at the start of a line, or after a "file:line:col: " or other
//     "...: " prefix, the first such one on the line;
//   - ", nya~" or " nya~" at the end of a line, before a closing "!", or before
//     the ": " that leads into an operating-system error, the first such one.
//
// A "Hiss!" or "nya~" anywhere else is part of what the message reports — a
// file name, a value, the program's own words — and is left alone. An empty
// word drops the marker along with the separator next to it, so that
// "Hiss! Division by zero, nya~" can become "error: Division by zero". A table
// with neither word, meow's included, leaves msg as it is.
func Revoice(msg string, table map[string]string) string {
	hiss, okH := table["Hiss!"]
	okH = okH && hiss != "Hiss!"
	nya, okN := table["nya~"]
	okN = okN && nya != "nya~"
	if !okH && !okN {
		return msg
	}
	lines := strings.Split(msg, "\n")
	for i, line := range lines {
		if okH {
			line = revoiceHiss(line, hiss)
		}
		if okN {
			line = revoiceNya(line, nya)
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// revoiceHiss puts w in place of the line's opening "Hiss!".
func revoiceHiss(line, w string) string {
	for from := 0; ; {
		i := strings.Index(line[from:], "Hiss!")
		if i < 0 {
			return line
		}
		i += from
		if i == 0 || strings.HasSuffix(line[:i], ": ") {
			rest := line[i+len("Hiss!"):]
			if w == "" {
				rest = strings.TrimPrefix(rest, " ")
			}
			return line[:i] + w + rest
		}
		from = i + len("Hiss!")
	}
}

// revoiceNya puts w in place of the line's closing "nya~".
func revoiceNya(line, w string) string {
	for from := 0; ; {
		i := strings.Index(line[from:], "nya~")
		if i < 0 {
			return line
		}
		i += from
		end := i + len("nya~")
		after := line[end:]
		sep := ""
		switch {
		case strings.HasSuffix(line[:i], ", "):
			sep = ", "
		case strings.HasSuffix(line[:i], " "):
			sep = " "
		}
		// meow leads into an operating-system error only with ", nya~: ", so
		// a " nya~: " without the comma is part of a name or a value.
		closes := after == "" || after == "!" || (sep == ", " && strings.HasPrefix(after, ": "))
		if closes && sep != "" {
			if w == "" {
				return line[:i-len(sep)] + after
			}
			return line[:i] + w + after
		}
		from = end
	}
}
