package formatter

import "testing"

// meow fmt rewrites the retired PascalCase sums and the retired builtin names
// to their cat words, and leaves a program's own declarations alone.
func TestFormatMigratesCatNames(t *testing.T) {
	in := "meow f(x int) Result[int, string] {\n  sniff (x > 0) {\n    Ok(x)\n  } scratch {\n    Err(\"no\")\n  }\n}\nnya(unwrap_or(f(1), 0))\nnya(to_string(Some(1)))\nnya(None)\n"
	want := "meow f(x int) landing[int, string] {\n  sniff (x > 0) {\n    landed(x)\n  } scratch {\n    tumbled(\"no\")\n  }\n}\nnya(settle(f(1), 0))\nnya(voice(caught(1)))\nnya(missed)\n"
	if got := FormatSource(in, "a.nyan"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatKeepsDeclaredOption(t *testing.T) {
	in := "kitty Option {\n  Some(value)\n  None\n}\nnya(Some(1))\n"
	if got := FormatSource(in, "a.nyan"); got != in {
		t.Errorf("got:\n%s\nwant it unchanged", got)
	}
}
