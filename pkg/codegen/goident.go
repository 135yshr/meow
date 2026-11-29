package codegen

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
	if goReserved[name] {
		return "meow_kw_" + name
	}
	return name
}
