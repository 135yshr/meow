package compiler_test

import "testing"

// A peek with no matching arm answers catnap. Where that lands in a function
// whose result is a native type, both backends refuse it the same way (2-D9);
// the compiled program used to fail while the playground handed catnap back.
func TestPeekWithNoMatchingArmAgreesAcrossBackends(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		output  string
		failure string
	}{
		{
			"bound to a variable it is catnap",
			"nyan x = peek(9) { 1 => 5 }\nnya(x)\n",
			"catnap\n",
			"",
		},
		{
			"caught when a typed function cannot return it",
			"meow s(x int) string {\n  bring peek(x) { 1 => \"a\", 2 => \"b\" }\n}\nnya(s(1))\nnya(s(3) ~> \"caught\")\n",
			"a\ncaught\n",
			"",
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
