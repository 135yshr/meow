package formatter

import (
	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/token"
)

// dropRetiredMarkers removes the marker that said a function is pure, which
// every function is now unless it is marked as having effects: meow's
// `trill`. It is a compile error and has no meaning left, so the function is
// just as it was without it. It reads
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
	if t.Type != token.RETIRED || t.Literal != "trill" {
		return false
	}
	switch toks[next(i+1)].Type {
	case token.FUNC, token.EFFECT:
		return true
	}
	return false
}
