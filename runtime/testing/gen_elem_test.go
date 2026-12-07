package meowtest

import (
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

// A list generator named with its element type makes lists of that type.
func TestGenForListOfString(t *testing.T) {
	for _, v := range genN(t, "list[string]", 7, 60) {
		for _, it := range v.(*meowrt.List).Items {
			if _, ok := it.(*meowrt.String); !ok {
				t.Fatalf("list[string] made an element of %T", it)
			}
		}
	}
}

func TestGenForNestedListOfUInt(t *testing.T) {
	for _, v := range genN(t, "list[list[uint]]", 7, 60) {
		for _, inner := range v.(*meowrt.List).Items {
			l, ok := inner.(*meowrt.List)
			if !ok {
				t.Fatalf("outer element is %T, not a list", inner)
			}
			for _, it := range l.Items {
				if _, ok := it.(*meowrt.UInt); !ok {
					t.Fatalf("inner element is %T, not a UInt", it)
				}
			}
		}
	}
}

func TestGenForListOfUnknown(t *testing.T) {
	for _, n := range []string{"list[nope]", "list[list[nope]]", "list[", "list[]", "list[int", "nope[int]"} {
		if _, ok := GenFor(n); ok {
			t.Errorf("GenFor(%q) should fail", n)
		}
	}
}

// A bare "list" is still a list of ints.
func TestGenForBareListIsInts(t *testing.T) {
	for _, v := range genN(t, "list", 7, 30) {
		for _, it := range v.(*meowrt.List).Items {
			if _, ok := it.(*meowrt.Int); !ok {
				t.Fatalf("list made an element of %T", it)
			}
		}
	}
}

// Shrinking a list of strings gives lists of strings, with the strings made
// shorter.
func TestShrinkListOfString(t *testing.T) {
	g, ok := GenFor("list[string]")
	if !ok {
		t.Fatal("no generator for list[string]")
	}
	in := meowrt.NewList(meowrt.NewString("abc"), meowrt.NewString("de"))
	cands := g.Shrink(in)
	if len(cands) == 0 {
		t.Fatal("no candidates")
	}
	shorter := false
	for _, c := range cands {
		items := c.(*meowrt.List).Items
		for _, it := range items {
			s, ok := it.(*meowrt.String)
			if !ok {
				t.Fatalf("candidate has element %T", it)
			}
			if len(items) == 2 && len(s.Val) < 3 && s.Val != "de" {
				shorter = true
			}
		}
	}
	if !shorter {
		t.Error("no candidate shortened a string")
	}
}
