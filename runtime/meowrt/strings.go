package meowrt

import "strings"

// requireString returns the value as a Go string, or a defect if it is not a
// String. A failure is not a String: it has to be handled before it is used.
func requireString(name, what string, v Value) string {
	s, ok := v.(*String)
	if !ok {
		typeName := "Unit"
		if v != nil {
			typeName = v.Type()
		}
		Defect("Hiss! %s requires a String %s, got %s, nya~", Word(name), what, typeName)
	}
	return s.Val
}

// Whiff reports whether s contains sub, as a Bool.
func Whiff(s, sub Value) Value {
	str := requireString("whiff", "haystack", s)
	needle := requireString("whiff", "needle", sub)
	return NewBool(strings.Contains(str, needle))
}

// Track returns the position of the first occurrence of sub in s, or -1 when it
// does not occur.
//
// The position counts characters, not bytes, so that it can be handed straight
// to Nibble — the two would otherwise disagree on multi-byte text.
func Track(s, sub Value) Value {
	str := requireString("track", "haystack", s)
	needle := requireString("track", "needle", sub)
	before, _, ok := strings.Cut(str, needle)
	if !ok {
		return NewInt(-1)
	}
	return NewInt(int64(len([]rune(before))))
}

// Shred splits s around each occurrence of sep, returning a List of the pieces.
// An empty separator splits s into its individual characters.
func Shred(s, sep Value) Value {
	str := requireString("shred", "value", s)
	separator := requireString("shred", "separator", sep)
	parts := strings.Split(str, separator)
	elems := make([]Value, len(parts))
	for i, p := range parts {
		elems[i] = NewString(p)
	}
	return NewList(elems...)
}

// Tangle concatenates the elements of a List into a single string, separated by
// sep. It is the inverse of Shred.
func Tangle(list, sep Value) Value {
	l := requireList("tangle", list)
	separator := requireString("tangle", "separator", sep)
	parts := make([]string, 0, l.Len())
	for v := range l.Iter() {
		s := requireString("tangle", "element", v)
		parts = append(parts, s)
	}
	return NewString(strings.Join(parts, separator))
}

// Nibble returns the substring of s from start up to but not including end,
// counted in characters rather than bytes so that multi-byte text behaves the
// way it reads. A negative index counts back from the end; the range is
// clamped to the bounds of s, and an inverted range yields "".
func Nibble(s, start, end Value) Value {
	str := requireString("nibble", "value", s)
	from, fb := TryAsInt(start)
	if fb != nil {
		return fb
	}
	to, fb := TryAsInt(end)
	if fb != nil {
		return fb
	}

	runes := []rune(str)
	n := int64(len(runes))
	from = clampIndex(from, n)
	to = clampIndex(to, n)
	if from >= to {
		return NewString("")
	}
	return NewString(string(runes[from:to]))
}

// clampIndex resolves a possibly negative index against a length of n and
// clamps it into [0, n].
func clampIndex(i, n int64) int64 {
	if i < 0 {
		i += n
	}
	if i < 0 {
		return 0
	}
	if i > n {
		return n
	}
	return i
}
