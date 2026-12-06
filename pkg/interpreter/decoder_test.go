package interpreter

import "testing"

// A decoder constant is a value: reading its name gives the decoder, which can
// be kept in a binding and applied.
func TestADecoderConstantIsAValueInTheInterpreter(t *testing.T) {
	got := runMeow(t, "nyan d = taste_int\nnya(d)\nnya(taste(d, 3))\nnya(taste(d, \"x\"))\n")
	want := "<palate>\nlanded(3)\ntumbled(at the top: expected int, found string)\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheInterpreterBuildsAndAppliesDecoders(t *testing.T) {
	got := runMeow(t, `kitty User { name: string, age: int, email: hunt[string] }
nyan user_palate = taste_map3(paw(n, a, e) { User(n, a, e) }, sniff_out("name", taste_string), sniff_out("age", taste_int), sniff_maybe("email", taste_string))
nya(taste(user_palate, {"name": "Tama", "age": 3}))
nya(taste(user_palate, {"name": "Tama", "age": "x"}))
nya(taste(taste_litter(taste_int), [1, 2, 3]))
nya(taste(taste_any([taste_int, taste_string]), 2.5))
`)
	want := "landed(User{name: Tama, age: 3, email: missed})\n" +
		"tumbled(at .age: expected int, found string)\n" +
		"landed([1, 2, 3])\n" +
		"tumbled(none of 2 decoders matched: (1) at the top: expected int, found float; (2) at the top: expected string, found float)\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
