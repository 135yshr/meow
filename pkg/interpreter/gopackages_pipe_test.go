package interpreter

import (
	"strings"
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

// An import inside a function is met before the program runs, as one at the top
// is, so a package that cannot be reached refuses the whole program and not
// the part after what it has printed.
func TestRefusalOfNestedImportComesBeforeAnyOutput(t *testing.T) {
	out, err := runGo(t, dialect.Meow, handTable(), "nya(\"before\")\nmeow f() int {\n  nab go \"net/http\"\n  bring 1\n}\nnya(f())\n")
	if out != "" || err == nil {
		t.Fatalf("out %q, err %v", out, err)
	}
	if !strings.Contains(err.Error(), `nab go "net/http"`) || !strings.Contains(err.Error(), "test.nyan:3:3") {
		t.Errorf("got %q", err)
	}
}

// A callback that ignores its argument must not take _ for one: the
// out-parameter is for a Go call, and a field of a kitty is not one.
func TestOutParameterIsRefusedInAKittyFieldCall(t *testing.T) {
	out, err := runGo(t, dialect.Meow, handTable(), `
kitty Box[T] {
  run: T
}
pounce meow go_[T](c T) int {
  c.run(_)
}
nyan b = Box(paw(x) { 7 })
nya(go_(b))
`)
	if err == nil || !strings.Contains(err.Error(), "_ marks a Go out-parameter, so it only goes in a call to a Go function") {
		t.Errorf("out %q, err %v", out, err)
	}
}
