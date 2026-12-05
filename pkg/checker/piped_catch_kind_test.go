package checker_test

import "testing"

// A handler on a call reached through a pipe is the same as a handler on the
// call written out: `raw |> parse catch err { err(err) }` passes the failure on
// exactly as `parse(raw) catch err { err(err) }` does. (The kind of failure is
// no longer part of a function's type, #254.)
func TestHandlerOfAPipedCallIsLikeTheCall(t *testing.T) {
	prelude := "fn parse(s string) int | error {\n  if s == \"\" { return err(\"empty\") }\n  return 1\n}\n"
	for name, body := range map[string]string{
		"direct":     "return parse(raw) catch e { err(e) }",
		"piped name": "return raw |> parse catch e { err(e) }",
		"piped call": "return raw |> parse() catch e { err(e) }",
	} {
		src := prelude + "fn again(raw string) int | error {\n  " + body + "\n}\n"
		if got := wskErrs(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}
