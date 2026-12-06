// Package dialect holds what one surface language on top of the shared
// compiler spells differently from another: which words are reserved and which
// token each one lexes to, which names reach which builtin, how a comment is
// written, how the pipe is written, and how a token is named in an error
// message.
//
// Everything past the parser — the AST, the checker, codegen, the interpreter
// and the runtime — is shared. A dialect only decides how a program is read.
// meow is the cat-themed original; Whisker is the plain-spoken one.
package dialect

import (
	"maps"
	"slices"
	"strings"

	"github.com/135yshr/meow/pkg/builtins"
	"github.com/135yshr/meow/pkg/token"
	"github.com/135yshr/meow/runtime/meowrt"
)

// Dialect is one surface language.
type Dialect struct {
	// Name is the dialect's own name, as the CLI is called: "meow" or
	// "whisker".
	Name string
	// Ext is the source file extension, dot included.
	Ext string
	// LineComment opens a comment that runs to the end of the line. The
	// comment token's literal keeps it.
	LineComment string
	// BlockOpen and BlockClose delimit a block comment. The comment token's
	// literal is what lies between them.
	BlockOpen, BlockClose string
	// Pipe is how the pipe operator is written.
	Pipe string
	// ShortBinding is true when a name is bound with `name := value`, and
	// `name T := value` with a type, rather than with a keyword. The keyword
	// that began a binding is then reserved and refused, so that the error can
	// point at `:=`.
	ShortBinding bool
	// Prefixes are the name prefixes that mark a test function in a test file.
	Prefixes Prefixes
	// RetiredPrefixes maps a prefix the dialect no longer reads to the one that
	// replaced it, so a function still written with the old one can be refused
	// with a rename instead of being left unrun. Nil when nothing was retired.
	RetiredPrefixes map[string]string
	// GoInstead, when set, means the dialect has none of meow's own packages
	// (file, http, ...): each is mapped to what a program writes instead, a Go
	// package to import or a sentence saying what to use.
	GoInstead map[string]string
	// RetiredPackages maps the path of one of meow's own packages that is gone
	// to the sentence saying which Go package to use instead.
	RetiredPackages map[string]string
	// ReturnWord is the word that was the return statement (meow: bring). It
	// is reserved (token.RETIRED) and the parser refuses it; only the
	// formatter, which migrates old sources, reads it as token.RETURN (see
	// WithReturn).
	ReturnWord string
	// Retired maps a builtin name that is gone, as the dialect wrote it, to
	// what its programs write instead. The builtin itself is not in
	// pkg/builtins any more: the name is only kept to say so.
	Retired map[string]string

	keywords map[string]token.TokenType
	// builtins maps a name as the dialect writes it to the builtin it reaches,
	// by the builtin's canonical name in pkg/builtins.
	builtins map[string]string
	// spelled maps a canonical builtin name back to the dialect's own.
	spelled map[string]string
	// tokenNames overrides how a token type is named in an error message.
	tokenNames map[token.TokenType]string
	// terms maps a word the checker's messages use — meow's: a keyword such
	// as bring, a type name such as basket, a construct such as kitty — to
	// the dialect's own word for it. A word missing here is the dialect's
	// word too.
	terms map[string]string
}

// Prefixes are the name prefixes by which a test file marks its functions.
// Every one is a table entry, so no prefix is written into codegen, the
// compiler or the CLI.
type Prefixes struct {
	// Test marks a function that asserts: it passes unless it fails.
	Test string
	// Prop marks a property test, run on generated inputs.
	Prop string
	// Fuzz marks a fuzz target, and the file prefix of a fuzz file.
	Fuzz string
	// Output marks a function whose printed output is compared with the
	// comment block at the end of its body (`Output:`), as Go's Example
	// functions are. It is the one prefix that differs between dialects.
	Output string
}

// RenamedPrefix reports whether name starts with a prefix the dialect retired,
// and if so returns name written with the prefix that replaced it.
func (d *Dialect) RenamedPrefix(name string) (renamed string, ok bool) {
	for _, old := range slices.Sorted(maps.Keys(d.RetiredPrefixes)) {
		if rest, found := strings.CutPrefix(name, old); found {
			if d.ShortBinding {
				return d.RetiredPrefixes[old] + Pascal(rest), true
			}
			return d.RetiredPrefixes[old] + rest, true
		}
	}
	return "", false
}

// HasPrefix reports whether name carries the test prefix. A prefix that ends in
// an underscore (meow's test_) is a plain prefix; one that does not (Whisker's
// test) must be followed by a capital or a digit, so that testimony is not a
// test and testParse is.
func HasPrefix(name, prefix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	if !ok || prefix == "" {
		return ok
	}
	if strings.HasSuffix(prefix, "_") {
		return true
	}
	if rest == "" {
		return false
	}
	r := rune(rest[0])
	return r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// TrimPrefix is name without the prefix, whichever way the prefix is written
// (see HasPrefix). For a prefix such as Whisker's, what is left starts with a
// capital: testParse is Parse.
func TrimPrefix(name, prefix string) string {
	return strings.TrimPrefix(name, prefix)
}

// Pascal writes a snake_case name as PascalCase: read_file is ReadFile.
func Pascal(name string) string {
	var b strings.Builder
	up := true
	for _, r := range name {
		if r == '_' {
			up = true
			continue
		}
		if up {
			b.WriteString(strings.ToUpper(string(r)))
			up = false
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Camel writes a snake_case name as camelCase: read_file is readFile. A name
// with no underscore is returned as it is, and leading and trailing
// underscores are dropped.
func Camel(name string) string {
	if !strings.Contains(name, "_") {
		return name
	}
	p := Pascal(name)
	if p == "" {
		return name
	}
	return strings.ToLower(p[:1]) + p[1:]
}

// Lookup returns the token type a word lexes to: a keyword's own type, or
// IDENT for anything the dialect does not reserve.
func (d *Dialect) Lookup(word string) token.TokenType {
	if t, ok := d.keywords[word]; ok {
		return t
	}
	return token.IDENT
}

// WithReturn is a copy of the dialect whose keyword table still maps
// ReturnWord to token.RETURN, so that an old source with a return statement
// can be read. It is for the formatter alone, which rewrites the returns it can;
// the compiler, the linter, the playground and every other reader use the
// dialect itself, which refuses the word.
func (d *Dialect) WithReturn() *Dialect {
	c := *d
	c.keywords = maps.Clone(d.keywords)
	c.keywords[d.ReturnWord] = token.RETURN
	return &c
}

// Keywords lists the dialect's reserved words, in order.
func (d *Dialect) Keywords() []string {
	return slices.Sorted(maps.Keys(d.keywords))
}

// Spelling returns the word the dialect writes a keyword token as.
func (d *Dialect) Spelling(t token.TokenType) (string, bool) {
	for word, kt := range d.keywords {
		if kt == t {
			return word, true
		}
	}
	return "", false
}

// Builtin answers which builtin a name reaches in this dialect, by its
// canonical name, when nothing the program bound has taken the name over.
func (d *Dialect) Builtin(name string) (canonical string, ok bool) {
	canonical, ok = d.builtins[name]
	return canonical, ok
}

// BuiltinName answers the name this dialect writes a builtin under, given its
// canonical name.
func (d *Dialect) BuiltinName(canonical string) (string, bool) {
	name, ok := d.spelled[canonical]
	return name, ok
}

// BuiltinNames lists every builtin name the dialect accepts, in order.
func (d *Dialect) BuiltinNames() []string {
	return slices.Sorted(maps.Keys(d.builtins))
}

// TokenName is how an error message names a token type.
func (d *Dialect) TokenName(t token.TokenType) string {
	if name, ok := d.tokenNames[t]; ok {
		return name
	}
	return t.String()
}

// Term is the dialect's word for what meow calls word, for an error message.
func (d *Dialect) Term(word string) string {
	if t, ok := d.terms[word]; ok {
		return t
	}
	return word
}

// Say is msg in the dialect's voice: meow's messages open with "Hiss!" and
// close with "nya~", and a dialect with its own words for those two says them
// instead. A meow message is returned as it is.
func (d *Dialect) Say(msg string) string {
	return meowrt.Revoice(msg, d.terms)
}

// RuntimeWords is the table a program of this dialect hands the runtime
// (meowrt.UseWords), so that its messages name the dialect's builtins and
// types: each builtin the dialect renames, under its canonical name, and the
// dialect's terms. Nil for a dialect that renames nothing, such as meow.
func (d *Dialect) RuntimeWords() map[string]string {
	m := make(map[string]string)
	for canonical, name := range d.spelled {
		if name != canonical {
			m[canonical] = name
		}
	}
	maps.Copy(m, d.terms)
	if len(m) == 0 {
		return nil
	}
	return m
}

// newDialect builds a dialect's builtin tables from its renames: every
// canonical builtin is reachable under its own name unless renamed, and a
// renamed builtin is reachable only under its new name.
func newDialect(d *Dialect, renames map[string]string) *Dialect {
	d.builtins = make(map[string]string)
	d.spelled = make(map[string]string)
	for _, canonical := range builtins.Names() {
		name := canonical
		if renamed, ok := renames[canonical]; ok {
			name = renamed
		}
		d.builtins[name] = canonical
		d.spelled[canonical] = name
	}
	return d
}

// SumPrefix opens the internal name of a built-in sum type or constructor: the
// AST holds Some as __Some, so that a program may declare a variant of its own
// called Some (see pkg/prelude).
const SumPrefix = "__"

var sumWords = map[string]bool{"Option": true, "Result": true, "Some": true, "None": true, "Ok": true, "Err": true}

// SharedWord is the shared word for the internal name of a built-in sum type
// or constructor (__Some is Some), and name itself for any other.
func SharedWord(name string) string {
	if word, ok := strings.CutPrefix(name, SumPrefix); ok && sumWords[word] {
		return word
	}
	return name
}

// SpellSum is how the dialect writes a name the AST holds: the internal name
// of a built-in sum type or constructor in the dialect's own word (meow:
// caught for __Some), any other name as it is. A nil dialect writes the shared
// word.
func (d *Dialect) SpellSum(name string) string {
	word := SharedWord(name)
	if word == name || d == nil {
		return word
	}
	return d.Term(word)
}
