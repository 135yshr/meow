package compiler_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func TestADecoderConstantIsReadAsAGoVariable(t *testing.T) {
	code := transpile(t, dialect.Meow, "nyan d = taste_int\nnya(taste(d, 1))\n")
	if !strings.Contains(code, "meow.TasteInt") {
		t.Errorf("want meow.TasteInt in:\n%s", code)
	}
	if strings.Contains(code, `BuiltinFunc("taste_int"`) {
		t.Errorf("a decoder constant is a value, not a function:\n%s", code)
	}
	code = transpile(t, dialect.Whisker, "d := asString\nprint(decode(d, \"x\"))\n")
	if !strings.Contains(code, "meow.TasteString") || !strings.Contains(code, "meow.Decode(") {
		t.Errorf("want meow.TasteString and meow.Decode in:\n%s", code)
	}
}

func TestADecoderBuilderIsCalledByItsGoFunction(t *testing.T) {
	code := transpile(t, dialect.Meow, `nyan d = taste_map3(paw(a, b, c) { a }, taste_int, taste_int, taste_int)`+"\n")
	if !strings.Contains(code, "meow.TasteMap3(") {
		t.Errorf("want meow.TasteMap3 in:\n%s", code)
	}
}

func TestADecoderBuilderNamedAsAValueIsAFunction(t *testing.T) {
	code := transpile(t, dialect.Meow, "nyan ds = lick([1, 2], taste_serve)\nnya(len(ds))\n")
	if !strings.Contains(code, `meow.BuiltinFunc("taste_serve", 1,`) {
		t.Errorf("want taste_serve as a function value in:\n%s", code)
	}
}

// Started green: both backends call the same runtime functions, and the
// interpreter reads the same words. The values are written out, not read from
// JSON, because the playground has no Go to read it with.
func TestDecodersGiveTheSameResultsInBothBackends(t *testing.T) {
	const wantMeow = `landed(User{name: Tama, age: 3, email: missed})
tumbled(at .age: expected int, found string)
tumbled(at .users[1].name: missing field)
tumbled(none of 2 decoders matched: (1) at .id: expected int, found float; (2) at .id: expected string, found float)
landed([1, 2, 3])
tumbled(at the top: expected basket, found litter)
tumbled(at .item: only big is known)
`
	const wantWhisker = `Ok(User{name: Tama, age: 3, email: None})
Err(at .age: expected Int, found String)
Err(at .users[1].name: missing field)
Err(none of 2 decoders matched: (1) at .id: expected Int, found Float; (2) at .id: expected String, found Float)
Ok([1, 2, 3])
Err(at the top: expected Dict, found List)
Err(at .item: only big is known)
`
	for d, c := range map[*dialect.Dialect]struct{ src, want string }{
		dialect.Meow: {want: wantMeow, src: `kitty User { name: string, age: int, email: hunt[string] }
nyan user = taste_map3(paw(n, a, e) { User(n, a, e) }, sniff_out("name", taste_string), sniff_out("age", taste_int), sniff_maybe("email", taste_string))
nya(taste(user, {"name": "Tama", "age": 3}))
nya(taste(user, {"name": "Tama", "age": "x"}))
nya(taste(sniff_out("users", taste_litter(user)), {"users": [{"name": "A", "age": 1}, {"age": 2}]}))
nya(taste(sniff_out("id", taste_any([taste_int, taste_string])), {"id": 1.5}))
nya(taste(taste_litter(taste_int), [1, 2, 3]))
nya(taste(taste_basket(taste_int), [1]))
nya(taste(sniff_out("item", taste_then(paw(k) { sniff(k == "big") { taste_serve(1) } scratch { taste_spit("only big is known") } }, sniff_out("kind", taste_string))), {"item": {"kind": "small"}}))
`},
		dialect.Whisker: {want: wantWhisker, src: `type User struct { name String, age Int, email Option[String] }
user := decodeMap3(fn(n, a, e) { User(n, a, e) }, field("name", asString), field("age", asInt), optionalField("email", asString))
print(decode(user, {"name": "Tama", "age": 3}))
print(decode(user, {"name": "Tama", "age": "x"}))
print(decode(field("users", asList(user)), {"users": [{"name": "A", "age": 1}, {"age": 2}]}))
print(decode(field("id", decodeOneOf([asInt, asString])), {"id": 1.5}))
print(decode(asList(asInt), [1, 2, 3]))
print(decode(asDict(asInt), [1]))
print(decode(field("item", decodeAndThen(fn(k) { if k == "big" { decodeSucceed(1) } else { decodeFail("only big is known") } }, field("kind", asString))), {"item": {"kind": "small"}}))
`},
	} {
		bin, interp := runBinary(t, d, c.src), runInterp(t, d, c.src)
		if bin != interp {
			t.Errorf("%s: binary %+v, interpreter %+v", d.Name, bin, interp)
		}
		if bin.stdout != c.want {
			t.Errorf("%s: printed\n%s\nwant\n%s", d.Name, bin.stdout, c.want)
		}
	}
}

func TestATypedFunctionThatDecodesBuildsAndRuns(t *testing.T) {
	const src = `meow age_of(v mystery) landing[int, string] {
  taste(sniff_out("age", taste_int), v)
}

nya(age_of({"age": 3}))
nya(age_of({"age": "x"}))
`
	out := runBinary(t, dialect.Meow, src)
	if out.stdout != "landed(3)\ntumbled(at .age: expected int, found string)\n" {
		t.Errorf("printed %q (stderr %q)", out.stdout, out.stderr)
	}
}
