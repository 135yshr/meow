package compiler_test

import (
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
