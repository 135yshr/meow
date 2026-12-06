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

// Word is the program's dialect's word for what meow calls w. The internal name
// of a built-in sum type or constructor (__Some) is looked up by its shared
// word (Some), so that it reads caught in meow and Some in Whisker.
func Word(w string) string {
	if rest, ok := strings.CutPrefix(w, internalPrefix); ok && sharedWords[rest] {
		w = rest
	}
	if t, ok := words[w]; ok {
		return t
	}
	return w
}

// displayName is how a type or variant of the given name is written in a
// message or a printed value: a built-in one in the program's dialect's word,
// any other as the program declared it.
func displayName(name string) string {
	if rest, ok := strings.CutPrefix(name, internalPrefix); ok && sharedWords[rest] {
		return Word(rest)
	}
	return name
}

// Say is msg in the program's dialect's voice. meow's messages open with
// "Hiss!" and close with "nya~"; a dialect with words of its own for those two
// says them instead.
func Say(msg string) string {
	return Revoice(msg, words)
}

// SayPanic is a recovered panic, r, as a message in the program's voice.
func SayPanic(r any) string {
	if v, ok := r.(*Violation); ok {
		return v.Report()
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
