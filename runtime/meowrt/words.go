package meowrt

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
