package formatter

import (
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// dropRetiredMarkers removes the marker that said a function is pure, which
// every function is now unless it is marked as having effects: Whisker's
// `pure` before `fn`, and meow's `trill`. Both are compile errors, and neither
// has any meaning left, so the function is just as it was without it. It reads
// tokens only, so that it works on a source the parser refuses for the marker.
func dropRetiredMarkers(d *dialect.Dialect, toks []token.Token) ([]token.Token, bool) {
	var out []token.Token
	changed := false
	for i, t := range toks {
		if retiredMarker(d, toks, i) {
			changed = true
			continue
		}
		out = append(out, t)
	}
	if !changed {
		return toks, false
	}
	return out, true
}

func retiredMarker(d *dialect.Dialect, toks []token.Token, i int) bool {
	t := toks[i]
	next := func(from int) int {
		for j := from; j < len(toks); j++ {
			if toks[j].Type != token.NEWLINE && toks[j].Type != token.COMMENT {
				return j
			}
		}
		return len(toks) - 1
	}
	if !d.ShortBinding {
		if t.Type != token.RETIRED || t.Literal != "trill" {
			return false
		}
		switch toks[next(i+1)].Type {
		case token.FUNC, token.EFFECT:
			return true
		}
		return false
	}
	if t.Type != token.IDENT || t.Literal != "pure" || toks[next(i+1)].Type != token.FUNC {
		return false
	}
	// `pure fn name` and `pure fn (r T) name` declare a function; `pure fn(int)
	// int := f` binds a variable called pure.
	j := next(i + 1)
	k := next(j + 1)
	switch toks[k].Type {
	case token.IDENT:
		return true
	case token.LPAREN:
		a := next(k + 1)
		b := next(a + 1)
		return toks[a].Type == token.IDENT && toks[b].Type == token.IDENT
	}
	return false
}

// renameReduce writes Whisker's reduce, which is fold now, as fold, where the
// program does not take either name for itself.
func renameReduce(m *migration) {
	if !m.d.ShortBinding || m.bound["reduce"] || m.funcDeclared("reduce") ||
		m.bound["fold"] || m.funcDeclared("fold") {
		return
	}
	for i, t := range m.toks {
		if t.Type != token.IDENT || t.Literal != "reduce" {
			continue
		}
		if i > 0 && m.toks[i-1].Type == token.DOT {
			continue
		}
		if i+1 < len(m.toks) && m.toks[i+1].Type != token.LPAREN {
			continue
		}
		m.replaces[i] = []token.Token{{Type: token.IDENT, Literal: "fold", Pos: t.Pos}}
	}
}
