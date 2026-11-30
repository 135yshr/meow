package codegen

import "strings"

const kwPrefix = "meow_kw_"

// goReserved holds the names Go would reject — or misread — as the name of a
// variable, function or parameter, plus the identifiers the generated program
// itself relies on (`main`, `init`, and the `meow` runtime alias). A Meow
// program may use any of them freely, so they are renamed on the way out.
var goReserved = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,
	"_": true, "main": true, "init": true, "meow": true,
}

// goIdent maps a Meow identifier to the name written in the generated Go.
// Only the emitted text changes; type information stays keyed by Meow names.
func goIdent(name string) string {
	// A name that already starts with the prefix is escaped too, so that no two
	// Meow names can come out the same (`main` and `meow_kw_main` would).
	//
	// So is a name that starts with two underscores. Every temporary the
	// generator declares does — __subject, __caller, __tail_n — and a Meow
	// binding of the same name would shadow it.
	if goReserved[name] || strings.HasPrefix(name, kwPrefix) || strings.HasPrefix(name, "__") {
		return kwPrefix + name
	}
	return name
}
