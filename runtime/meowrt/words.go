package meowrt

import "strings"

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

// Revoice is msg in the voice the table gives: its word for "Hiss!" in place
// of each "Hiss!", and its word for "nya~" in place of each "nya~". An empty
// word drops the marker along with the separator before it, so that
// "Hiss! Division by zero, nya~" can become "error: Division by zero". A table
// with neither word, meow's included, leaves msg as it is.
func Revoice(msg string, table map[string]string) string {
	if hiss, ok := table["Hiss!"]; ok && hiss != "Hiss!" {
		if hiss == "" {
			msg = strings.ReplaceAll(msg, "Hiss! ", "")
		}
		msg = strings.ReplaceAll(msg, "Hiss!", hiss)
	}
	if nya, ok := table["nya~"]; ok && nya != "nya~" {
		if nya == "" {
			msg = strings.ReplaceAll(msg, ", nya~", "")
			msg = strings.ReplaceAll(msg, " nya~", "")
		}
		msg = strings.ReplaceAll(msg, "nya~", nya)
	}
	return msg
}
