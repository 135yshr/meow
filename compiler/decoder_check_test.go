package compiler_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func TestDecoderIsATypeWithOneTypeArgument(t *testing.T) {
	wantNoErrors(t, dialect.Meow, "meow f(d palate[int]) int { 1 }\nmeow g(d palate[litter[int]]) int { 1 }\nmeow h(d palate[hunt[string]]) int { 1 }\n")
}

func TestDecoderTakesExactlyOneTypeArgument(t *testing.T) {
	wantError(t, dialect.Meow, "meow f(d palate[int, int]) int { 1 }\n", "palate takes 1 type argument(s) but 2 are given")
}

func TestABareDecoderIsADecoderOfWhatIsNotKnown(t *testing.T) {
	wantError(t, dialect.Meow, "nyan x palate = 1\n", "declared as palate[mystery] but assigned int")
}

func TestTheScalarDecodersAreDecodersOfTheirType(t *testing.T) {
	for src, want := range map[string]string{
		"nyan x int = taste_int\n":    "assigned palate[int]",
		"nyan x int = taste_float\n":  "assigned palate[float]",
		"nyan x int = taste_string\n": "assigned palate[string]",
		"nyan x int = taste_bool\n":   "assigned palate[bool]",
	} {
		wantError(t, dialect.Meow, src, want)
	}
}

func TestTheDecoderBuildersGiveDecodersOfWhatTheyRead(t *testing.T) {
	for src, want := range map[string]string{
		"nyan x int = sniff_out(\"age\", taste_int)\n":                            "assigned palate[int]",
		"nyan x int = taste_litter(taste_int)\n":                                  "assigned palate[list[int]]",
		"nyan x int = taste_basket(taste_string)\n":                               "assigned palate[basket[string]]",
		"nyan x int = sniff_maybe(\"email\", taste_string)\n":                     "assigned palate[hunt[string]]",
		"nyan x int = taste_litter(sniff_out(\"a\", taste_litter(taste_bool)))\n": "assigned palate[list[list[bool]]]",
	} {
		wantError(t, dialect.Meow, src, want)
	}
}

// Arguments stay on one line: the parser does not read a call's arguments over
// several lines yet.
const userDecoderMeow = `kitty User { name: string, age: int, email: hunt[string] }

nyan user_palate = taste_map3(paw(n, a, e) { User(n, a, e) }, sniff_out("name", taste_string), sniff_out("age", taste_int), sniff_maybe("email", taste_string))
`

func TestDecodeMap3GivesADecoderOfWhatTheFunctionMakes(t *testing.T) {
	wantError(t, dialect.Meow, userDecoderMeow+"nyan x int = user_palate\n", "assigned palate[User]")
}

func TestDecodeGivesAResultOfWhatTheDecoderReads(t *testing.T) {
	wantNoErrors(t, dialect.Meow, userDecoderMeow+"meow load(v mystery) landing[User, string] { taste(user_palate, v) }\n")
	wantError(t, dialect.Meow, userDecoderMeow+"nyan r landing[int, string] = taste(user_palate, 1)\n", "assigned landing[User, string]")
}

func TestDecodeMapNTakesAFunctionAndNDecoders(t *testing.T) {
	for n := 1; n <= 8; n++ {
		name := "taste_map"
		if n > 1 {
			name = fmt.Sprintf("taste_map%d", n)
		}
		params := strings.TrimSuffix(strings.Repeat("q, ", n), ", ")
		decs := strings.TrimSuffix(strings.Repeat("taste_int, ", n), ", ")
		wantError(t, dialect.Meow, fmt.Sprintf("nyan x int = %s(paw(%s) { \"s\" }, %s)\n", name, params, decs), "assigned palate[string]")
		// One decoder short is the wrong count.
		if n > 1 {
			short := strings.TrimSuffix(strings.Repeat("taste_int, ", n-1), ", ")
			wantError(t, dialect.Meow, fmt.Sprintf("nyan x = %s(paw(%s) { 1 }, %s)\n", name, params, short), fmt.Sprintf("%s requires %d argument(s), got %d", name, n+1, n))
		}
	}
	wantError(t, dialect.Meow, "nyan x = taste_map9(paw(a) { a }, taste_int)\n", "undefined variable taste_map9")
}

func TestAndThenSucceedFailAndOneOfGiveDecoders(t *testing.T) {
	for src, want := range map[string]string{
		"nyan x int = taste_serve(3)\n":                                     "assigned palate[int]",
		"nyan x int = taste_serve(\"s\")\n":                                 "assigned palate[string]",
		"nyan x int = taste_spit(\"no\")\n":                                 "assigned palate[mystery]",
		"nyan x int = taste_any([taste_string, taste_string])\n":            "assigned palate[string]",
		"nyan x int = taste_then(paw(n) { taste_serve(1.5) }, taste_int)\n": "assigned palate[float]",
	} {
		wantError(t, dialect.Meow, src, want)
	}
}

func TestADecoderIsNotCalled(t *testing.T) {
	wantError(t, dialect.Meow, "nyan x = taste_int()\n", "taste_int is a decoder, not a function, and cannot be called")
	wantError(t, dialect.Meow, "nyan x = taste_int(3)\n", "taste_int is a decoder, not a function, and cannot be called")
}

// Started green: a binding takes a builtin's name over, as it does for any.
func TestAUserBindingNamedLikeADecoderBuiltinTakesItsPlace(t *testing.T) {
	wantNoErrors(t, dialect.Meow, "meow sniff_out(x int) int { x + 1 }\nnyan taste = paw(a, b) { a + b }\nnya(sniff_out(1) + taste(1, 2))\n")
	// A name that a binding took is no decoder constant.
	wantNoErrors(t, dialect.Meow, "meow f(taste_int int) int { taste_int + 1 }\nnya(f(1))\n")
}
