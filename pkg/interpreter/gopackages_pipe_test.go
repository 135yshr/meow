package interpreter

import (
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// A Go function is piped into as it is called: the piped value is its first
// argument, in every form the pipe has.
func TestGoMemberPipe(t *testing.T) {
	got := runMeowGo(t, `
nab go "strings"
nab go "encoding/json"
pounce meow show() {
  nya("cat" |=| strings.to_upper)
  nya("cat" |=| strings.repeat(2))
  nya("{\"a\": 1}" |=| json.unmarshal(_))
}
show()
`)
	if got != "CAT\ncatcat\nlanded({a: 1})\n" {
		t.Errorf("got %q", got)
	}
	out, err := runGo(t, dialect.Whisker, handTable(), `import go "strings"
import go "encoding/json"
effect fn show() {
  print("cat" |> strings.toUpper)
  print("cat" |> strings.repeat(2))
  print("{\"a\": 1}" |> json.unmarshal(_))
}
show()
`)
	if err != nil {
		t.Fatalf("whisker: %v\n%s", err, out)
	}
	if out != "CAT\ncatcat\nOk({a: 1})\n" {
		t.Errorf("whisker: got %q", out)
	}
}
