package compiler_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

func TestDecoderIsATypeWithOneTypeArgument(t *testing.T) {
	wantNoErrors(t, dialect.Whisker, "fn f(d Decoder[Int]) Int { 1 }\nfn g(d Decoder[List[Int]]) Int { 1 }\nfn h(d Decoder[Option[String]]) Int { 1 }\n")
	wantNoErrors(t, dialect.Meow, "meow f(d palate[int]) int { 1 }\nmeow g(d palate[litter[int]]) int { 1 }\nmeow h(d palate[hunt[string]]) int { 1 }\n")
}

func TestDecoderTakesExactlyOneTypeArgument(t *testing.T) {
	wantError(t, dialect.Whisker, "fn f(d Decoder[Int, Int]) Int { 1 }\n", "Decoder takes 1 type argument(s) but 2 are given")
	wantError(t, dialect.Meow, "meow f(d palate[int, int]) int { 1 }\n", "palate takes 1 type argument(s) but 2 are given")
}

func TestABareDecoderIsADecoderOfWhatIsNotKnown(t *testing.T) {
	wantError(t, dialect.Whisker, "x Decoder := 1\n", "declared as Decoder[Dynamic] but assigned Int")
	wantError(t, dialect.Meow, "nyan x palate = 1\n", "declared as palate[mystery] but assigned int")
}

func TestTheScalarDecodersAreDecodersOfTheirType(t *testing.T) {
	for src, want := range map[string]string{
		"x Int := asInt\n":    "assigned Decoder[Int]",
		"x Int := asFloat\n":  "assigned Decoder[Float]",
		"x Int := asString\n": "assigned Decoder[String]",
		"x Int := asBool\n":   "assigned Decoder[Bool]",
	} {
		wantError(t, dialect.Whisker, src, want)
	}
	wantError(t, dialect.Meow, "nyan x int = taste_int\n", "assigned palate[int]")
}

func TestTheDecoderBuildersGiveDecodersOfWhatTheyRead(t *testing.T) {
	for src, want := range map[string]string{
		"x Int := field(\"age\", asInt)\n":                "assigned Decoder[Int]",
		"x Int := asList(asInt)\n":                        "assigned Decoder[List[Int]]",
		"x Int := asDict(asString)\n":                     "assigned Decoder[Dict[String]]",
		"x Int := optionalField(\"email\", asString)\n":   "assigned Decoder[Option[String]]",
		"x Int := asList(field(\"a\", asList(asBool)))\n": "assigned Decoder[List[List[Bool]]]",
	} {
		wantError(t, dialect.Whisker, src, want)
	}
	wantError(t, dialect.Meow, "nyan x int = sniff_maybe(\"email\", taste_string)\n", "assigned palate[hunt[string]]")
}

// Arguments stay on one line: neither dialect reads a call's arguments over
// several lines yet.
const userDecoderWhisker = `type User struct { name String, age Int, email Option[String] }

userDecoder := decodeMap3(fn(n, a, e) { User(n, a, e) }, field("name", asString), field("age", asInt), optionalField("email", asString))
`

const userDecoderMeow = `kitty User { name: string, age: int, email: hunt[string] }

nyan user_palate = taste_map3(paw(n, a, e) { User(n, a, e) }, sniff_out("name", taste_string), sniff_out("age", taste_int), sniff_maybe("email", taste_string))
`

func TestDecodeMap3GivesADecoderOfWhatTheFunctionMakes(t *testing.T) {
	wantError(t, dialect.Whisker, userDecoderWhisker+"x Int := userDecoder\n", "assigned Decoder[User]")
	wantError(t, dialect.Meow, userDecoderMeow+"nyan x int = user_palate\n", "assigned palate[User]")
}

func TestDecodeGivesAResultOfWhatTheDecoderReads(t *testing.T) {
	wantNoErrors(t, dialect.Whisker, userDecoderWhisker+"fn load(v Dynamic) Result[User, String] { decode(userDecoder, v) }\n")
	wantNoErrors(t, dialect.Meow, userDecoderMeow+"meow load(v mystery) landing[User, string] { taste(user_palate, v) }\n")
	wantError(t, dialect.Whisker, userDecoderWhisker+"r Result[Int, String] := decode(userDecoder, 1)\n", "assigned Result[User, String]")
	wantError(t, dialect.Meow, userDecoderMeow+"nyan r landing[int, string] = taste(user_palate, 1)\n", "assigned landing[User, string]")
}

func TestDecodeMapNTakesAFunctionAndNDecoders(t *testing.T) {
	for n := 1; n <= 8; n++ {
		name, canon := "decodeMap", "taste_map"
		if n > 1 {
			name, canon = fmt.Sprintf("decodeMap%d", n), fmt.Sprintf("taste_map%d", n)
		}
		params := strings.TrimSuffix(strings.Repeat("p, ", n), ", ")
		decs := strings.TrimSuffix(strings.Repeat("asInt, ", n), ", ")
		wantError(t, dialect.Whisker, fmt.Sprintf("x Int := %s(fn(%s) { \"s\" }, %s)\n", name, params, decs), "assigned Decoder[String]")
		wantError(t, dialect.Meow, fmt.Sprintf("nyan x int = %s(paw(%s) { \"s\" }, %s)\n", canon, strings.ReplaceAll(params, "p", "q"), strings.ReplaceAll(decs, "asInt", "taste_int")), "assigned palate[string]")
		// One decoder short is the wrong count.
		if n > 1 {
			short := strings.TrimSuffix(strings.Repeat("asInt, ", n-1), ", ")
			wantError(t, dialect.Whisker, fmt.Sprintf("x := %s(fn(%s) { 1 }, %s)\n", name, params, short), fmt.Sprintf("%s requires %d argument(s), got %d", name, n+1, n))
		}
	}
	wantError(t, dialect.Whisker, "x := decodeMap9(fn(a) { a }, asInt)\n", "undefined variable decodeMap9")
	wantError(t, dialect.Meow, "nyan x = taste_map9(paw(a) { a }, taste_int)\n", "undefined variable taste_map9")
}

func TestAndThenSucceedFailAndOneOfGiveDecoders(t *testing.T) {
	for src, want := range map[string]string{
		"x Int := decodeSucceed(3)\n":                                     "assigned Decoder[Int]",
		"x Int := decodeSucceed(\"s\")\n":                                 "assigned Decoder[String]",
		"x Int := decodeFail(\"no\")\n":                                   "assigned Decoder[Dynamic]",
		"x Int := decodeOneOf([asInt, asInt])\n":                          "assigned Decoder[Int]",
		"x Int := decodeAndThen(fn(n) { decodeSucceed(\"s\") }, asInt)\n": "assigned Decoder[String]",
	} {
		wantError(t, dialect.Whisker, src, want)
	}
	wantError(t, dialect.Meow, "nyan x int = taste_any([taste_string, taste_string])\n", "assigned palate[string]")
	wantError(t, dialect.Meow, "nyan x int = taste_then(paw(n) { taste_serve(1.5) }, taste_int)\n", "assigned palate[float]")
}

func TestADecoderIsNotCalled(t *testing.T) {
	wantError(t, dialect.Whisker, "x := asInt()\n", "asInt is a decoder, not a function, and cannot be called")
	wantError(t, dialect.Meow, "nyan x = taste_int()\n", "taste_int is a decoder, not a function, and cannot be called")
	wantError(t, dialect.Whisker, "x := asInt(3)\n", "asInt is a decoder, not a function, and cannot be called")
}

// Started green: a binding takes a builtin's name over, as it does for any.
func TestAUserBindingNamedLikeADecoderBuiltinTakesItsPlace(t *testing.T) {
	wantNoErrors(t, dialect.Whisker, "fn field(x Int) Int { x + 1 }\ndecode := fn(a, b) { a + b }\nprint(field(1) + decode(1, 2))\n")
	wantNoErrors(t, dialect.Meow, "meow sniff_out(x int) int { x + 1 }\nnyan taste = paw(a, b) { a + b }\nnya(sniff_out(1) + taste(1, 2))\n")
	// A name that a binding took is no decoder constant.
	wantNoErrors(t, dialect.Whisker, "fn f(asInt Int) Int { asInt + 1 }\nprint(f(1))\n")
}
