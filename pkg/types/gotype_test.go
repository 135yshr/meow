package types

import "testing"

func TestGoTypeEqualsIsPackageAndName(t *testing.T) {
	u := GoType{Pkg: "net/url", Name: "URL"}
	if !u.Equals(GoType{Pkg: "net/url", Name: "URL"}) {
		t.Error("the same package and name must be equal")
	}
	if u.Equals(GoType{Pkg: "example.com/other/url", Name: "URL"}) {
		t.Error("the same name in another package must differ")
	}
	if u.Equals(GoType{Pkg: "net/url", Name: "Values"}) {
		t.Error("another name in the same package must differ")
	}
	if u.Equals(IntType{}) || (IntType{}).Equals(u) {
		t.Error("a Go type with no representation is not an int")
	}
}

func TestGoTypeIsWrittenAsPackageDotName(t *testing.T) {
	u := GoType{Pkg: "net/url", PkgName: "url", Name: "URL"}
	if got := u.String(); got != "url.URL" {
		t.Errorf("String = %q", got)
	}
	// The same in both dialects: the word of no built-in type is changed.
	if got := Spell(u, func(w string) string { return "X" + w }); got != "url.URL" {
		t.Errorf("Spell = %q", got)
	}
	if got := (GoType{Pkg: "net/http", Name: "Request"}).String(); got != "http.Request" {
		t.Errorf("without PkgName: %q", got)
	}
	if got := Spell(ListType{Elem: u}, func(w string) string { return "L" + w }); got != "Llist[url.URL]" {
		t.Errorf("nested Spell = %q", got)
	}
}

func TestGoTypeWithReprIsCompatibleBothWays(t *testing.T) {
	dur := GoType{Pkg: "time", Name: "Duration", Repr: IntType{}}
	tm := GoType{Pkg: "time", Name: "Time", Repr: StringType{}}
	vals := GoType{Pkg: "net/url", Name: "Values", Repr: MapType{Val: ListType{Elem: StringType{}}}}
	for _, tc := range []struct {
		g    GoType
		repr Type
		not  Type
	}{
		{dur, IntType{}, StringType{}},
		{tm, StringType{}, IntType{}},
		{vals, MapType{Val: ListType{Elem: StringType{}}}, MapType{Val: IntType{}}},
	} {
		if !tc.g.Equals(tc.repr) || !tc.repr.Equals(tc.g) {
			t.Errorf("%s and %s must agree both ways", tc.g, tc.repr)
		}
		if tc.g.Equals(tc.not) || tc.not.Equals(tc.g) {
			t.Errorf("%s and %s must not agree", tc.g, tc.not)
		}
	}
	if !(ListType{Elem: dur}).Equals(ListType{Elem: IntType{}}) || !(ListType{Elem: IntType{}}).Equals(ListType{Elem: dur}) {
		t.Error("a list of durations and a list of ints must agree")
	}
	if dur.Equals(tm) {
		t.Error("two Go types stay apart, whatever they are read as")
	}
}
