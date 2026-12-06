package compiler_test

import "testing"

// A peek has to cover what it is given, so it always takes an arm; the way to
// answer nothing for the values that are not wanted is an arm that says None.
// Where a value of the wrong type lands in a function whose result is a native
// type, both backends refuse it the same way (2-D9), with a defect.
func TestPeekAnsweringNoneAgreesAcrossBackends(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		output  string
		failure string
	}{
		{
			"bound to a variable it is missed",
			"nyan x = peek(9) { 1 => caught(5), _ => missed }\nnya(x)\n",
			"missed\n",
			"",
		},
		{
			"a defect when a typed function cannot return it",
			"meow s(x int) string {\n  nyan id = paw(v) { v }\n  bring peek(x) { 1 => \"a\", 2 => \"b\", _ => id(x) }\n}\nnya(s(1))\nnya(s(3))\n",
			"a\n",
			"prog.nyan:3:3: Hiss! expected string but got Int, nya~",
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
