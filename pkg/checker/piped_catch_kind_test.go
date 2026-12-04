package checker_test

import "testing"

// A handler knows what its error carries from the call it catches. A call
// reached through a pipe is the same call, so the handler must know as much:
// `raw |> parse catch err { fail(err) }` in a `| ParseError` function passes
// the ParseError on, exactly as `parse(raw) catch err { fail(err) }` does.
func TestHandlerKnowsTheKindOfAPipedCall(t *testing.T) {
	prelude := "type ParseError struct {\n  Empty\n  BadDigit(ch string)\n}\n" +
		"fn parse(s string) int | ParseError {\n  if s == \"\" { fail(Empty) }\n  return 1\n}\n"
	for name, body := range map[string]string{
		"direct":     "return parse(raw) catch err { fail(err) }",
		"piped name": "return raw |> parse catch err { fail(err) }",
		"piped call": "return raw |> parse() catch err { fail(err) }",
	} {
		src := prelude + "fn again(raw string) int | ParseError {\n  " + body + "\n}\n"
		if got := recoverErrors(t, src); got != "" {
			t.Errorf("%s: unexpected errors:\n%s", name, got)
		}
	}
}

// The kind still has to match: an error from a function that fails with any
// error is not known to carry a ParseError, piped or not.
func TestHandlerOfAPipedCallStillChecksTheKind(t *testing.T) {
	src := "type ParseError struct {\n  Empty\n}\n" +
		"fn loose(s string) int | error {\n  fail(\"e\")\n}\n" +
		"fn again(raw string) int | ParseError {\n  return raw |> loose catch err { fail(err) }\n}\n"
	if got := recoverErrors(t, src); got == "" {
		t.Error("an error of any kind was passed on as a ParseError without complaint")
	}
}
