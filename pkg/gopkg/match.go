package gopkg

import (
	"slices"
	"strings"
)

// Match finds the exported name a program meant by written.
//
// The spelling a program uses is Go's with the first letter lowered and, in
// meow, the underscores added: time.rfc3339 and json.html_escape both mean
// names Go capitalises differently. Match tries, in order:
//
//  1. the name the older rule made (first letter up, underscores dropped), so
//     a spelling that already worked keeps its meaning;
//  2. a name that differs from written, underscores removed, in case alone.
//
// One such name is the pick. Several are returned as sorted candidates, and
// none gives neither. Underscores a Go name has itself (O_RDONLY) are not
// removed, so only the Go spelling reaches them.
func Match(written string, names []string) (pick string, candidates []string) {
	if old := Spell(written); slices.Contains(names, old) {
		return old, nil
	}
	flat := strings.ReplaceAll(written, "_", "")
	var found []string
	for _, n := range names {
		if strings.EqualFold(n, flat) {
			found = append(found, n)
		}
	}
	if len(found) == 1 {
		return found[0], nil
	}
	slices.Sort(found)
	return "", found
}

// Spell is the name Go would write for a name spelled the meow way: the first
// letter up, and the letter after each underscore up with the underscore
// dropped. A name starting with a capital is already Go's own and is kept.
func Spell(member string) string {
	if member == "" {
		return member
	}
	if r := member[0]; r >= 'A' && r <= 'Z' {
		return member
	}
	var b strings.Builder
	up := true
	for _, r := range member {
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
