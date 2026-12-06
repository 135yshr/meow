package verify

import (
	"fmt"
	"math/big"
	"strings"
)

// sexp is an S-expression of the solver's answer: an atom, or a list of them.
type sexp struct {
	atom string
	list []sexp
}

func (e sexp) isAtom() bool { return e.list == nil }

// readSexps reads every S-expression in text. A symbol quoted with bars is read
// without them.
func readSexps(text string) []sexp {
	var toks []string
	for i := 0; i < len(text); {
		switch text[i] {
		case '(', ')':
			toks = append(toks, text[i:i+1])
			i++
		case ' ', '\t', '\n', '\r':
			i++
		case '|':
			j := strings.IndexByte(text[i+1:], '|')
			if j < 0 {
				j = len(text) - i - 1
			}
			toks = append(toks, text[i+1:i+1+j])
			i += j + 2
		default:
			j := i
			for j < len(text) && !strings.ContainsRune("() \t\n\r", rune(text[j])) {
				j++
			}
			toks = append(toks, text[i:j])
			i = j
		}
	}
	var out []sexp
	for len(toks) > 0 {
		var e sexp
		e, toks = readSexp(toks)
		out = append(out, e)
	}
	return out
}

func readSexp(toks []string) (e sexp, rest []string) {
	switch toks[0] {
	case "(":
		toks = toks[1:]
		list := []sexp{}
		for len(toks) > 0 && toks[0] != ")" {
			var el sexp
			el, toks = readSexp(toks)
			list = append(list, el)
		}
		if len(toks) > 0 {
			toks = toks[1:]
		}
		return sexp{list: list}, toks
	case ")":
		return sexp{list: []sexp{}}, toks[1:]
	}
	return sexp{atom: toks[0]}, toks[1:]
}

// parseModel reads z3's answer to get-value, `((x #x...) (xs (cons_L #x...
// nil_L)))`, into symbol → value.
func parseModel(text string) map[string]sexp {
	m := map[string]sexp{}
	for _, top := range readSexps(text) {
		for _, pair := range top.list {
			if len(pair.list) == 2 && pair.list[0].isAtom() {
				m[pair.list[0].atom] = pair.list[1]
			}
		}
	}
	return m
}

// formatModel writes a counterexample's parameters as `x = 1, y = -2`: each
// number read as signed or unsigned the way its type is, a list as `[1, 2]`,
// and a tuple, whose elements are parameters of their own, put back together
// as `(1, true)`.
func formatModel(params []Param, model map[string]sexp) string {
	var parts []string
	for i := 0; i < len(params); {
		p := params[i]
		if p.Path == nil {
			parts = append(parts, fmt.Sprintf("%s = %s", p.Name, decode(valueOf(model, p), p)))
			i++
			continue
		}
		j := i + 1
		for j < len(params) && params[j].Name == p.Name && params[j].Path != nil {
			j++
		}
		parts = append(parts, fmt.Sprintf("%s = %s", p.Name, tuple(params[i:j], 0, model)))
		i = j
	}
	return strings.Join(parts, ", ")
}

// valueOf is the value the model gives a parameter. z3 leaves out a value that
// does not matter: any will do.
func valueOf(model map[string]sexp, p Param) sexp {
	if v, ok := model[p.Sym]; ok {
		return v
	}
	switch {
	case p.Elem != nil:
		return sexp{atom: "nil"}
	case p.Bits == 0:
		return sexp{atom: "false"}
	}
	return sexp{atom: "#x0"}
}

// tuple writes the elements of a tuple parameter, whose paths agree before
// depth, as one tuple.
func tuple(elems []Param, depth int, model map[string]sexp) string {
	var parts []string
	for i := 0; i < len(elems); {
		if len(elems[i].Path) == depth+1 {
			parts = append(parts, decode(valueOf(model, elems[i]), elems[i]))
			i++
			continue
		}
		j := i + 1
		for j < len(elems) && len(elems[j].Path) > depth+1 && elems[j].Path[depth] == elems[i].Path[depth] {
			j++
		}
		parts = append(parts, tuple(elems[i:j], depth+1, model))
		i = j
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// unwrapAs takes off the sort a constructor is sometimes given, as in
// (as nil_L L).
func unwrapAs(v sexp) sexp {
	if !v.isAtom() && len(v.list) == 3 && v.list[0].atom == "as" {
		return v.list[1]
	}
	return v
}

// decode writes a value of the solver's as the program would.
func decode(v sexp, p Param) string {
	v = unwrapAs(v)
	if p.Elem != nil {
		var items []string
		for !v.isAtom() && len(v.list) == 3 && strings.HasPrefix(v.list[0].atom, "cons_") {
			items = append(items, decode(v.list[1], *p.Elem))
			v = unwrapAs(v.list[2])
		}
		return "[" + strings.Join(items, ", ") + "]"
	}
	lit := v.atom
	if lit == "true" || lit == "false" {
		return lit
	}
	n := new(big.Int)
	switch {
	case strings.HasPrefix(lit, "#x"):
		n.SetString(lit[2:], 16)
	case strings.HasPrefix(lit, "#b"):
		n.SetString(lit[2:], 2)
	}
	if p.Signed && p.Bits > 0 && n.Bit(p.Bits-1) == 1 {
		n.Sub(n, new(big.Int).Lsh(big.NewInt(1), uint(p.Bits)))
	}
	return n.String()
}
