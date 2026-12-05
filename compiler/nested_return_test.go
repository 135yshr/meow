package compiler_test

import "testing"

// A nested function is not held to a top-level function of the same name, and a
// return-type mismatch is blamed on the line that returned it.
func TestTypedReturnChecksFollowTheDeclarationThatRuns(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		output  string
		failure string
	}{
		{
			"a nested function shadowing a typed top-level one",
			"meow pick() int {\n  bring 1\n}\nmeow outer() string {\n  meow pick() string {\n    bring \"s\"\n  }\n  bring pick()\n}\nnya(outer(), pick())\n",
			"s 1\n",
			"",
		},
		{
			"a mismatch is blamed on the returning line",
			"pounce meow s(x int) string {\n  nya(\"in\")\n  bring peek(x) { 1 => \"a\", _ => catnap }\n}\nnya(s(2))\n",
			"in\n",
			"prog.nyan:3:3: Hiss! expected string but got Nil, nya~",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, backend := range []struct {
				name string
				run  func(*testing.T, string) (string, string)
			}{
				{"compiled", runCompiled},
				{"interpreted", runInterpreted},
			} {
				output, failure := backend.run(t, tt.source)
				if output != tt.output {
					t.Errorf("%s printed %q, want %q", backend.name, output, tt.output)
				}
				if failure != tt.failure {
					t.Errorf("%s failed with %q, want %q", backend.name, failure, tt.failure)
				}
			}
		})
	}
}
