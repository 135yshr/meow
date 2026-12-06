package checker_test

import (
	"strings"
	"testing"
)

func TestOutParamGoesOnlyWhereTheParameterIsAPointerOrAny(t *testing.T) {
	tests := []struct{ imports, expr, want string }{
		{"nab go \"encoding/json\"\n", "json.unmarshal(\"{}\", _)", ""},
		{"nab go \"fmt\"\n", "fmt.sprintf(\"%v\", _)", ""},
		{"nab go \"fmt\"\n", "fmt.sprintf(\"%v %v\", 1, _)", ""},
		{"nab go \"encoding/json\"\n", "json.unmarshal(_, _)", "json.unmarshal argument 1: _ marks where a Go function writes its result, so the parameter has to be a pointer or any; this one is string"},
		{"nab go \"strings\"\n", "strings.to_upper(_)", "strings.to_upper argument 1: _ marks where a Go function writes its result, so the parameter has to be a pointer or any; this one is string"},
		// The value on the pipe's left is argument 1.
		{"nab go \"strings\"\n", "\"a\" |=| strings.count(_)", "strings.count argument 2: _ marks"},
	}
	for _, tt := range tests {
		_, errs := varOf(t, tt.imports, tt.expr)
		if tt.want == "" {
			if errs != "" {
				t.Errorf("%s: unexpected errors %q", tt.expr, errs)
			}
			continue
		}
		if !strings.Contains(errs, tt.want) {
			t.Errorf("%s: errors %q, want %q", tt.expr, errs, tt.want)
		}
	}
}

func TestOutParamsFoldIntoTheResult(t *testing.T) {
	got, errs := varOf(t, "nab go \"fmt\"\n", "fmt.sprintf(\"%v\", _)")
	if errs != "" || got != "(any, string)" {
		t.Errorf("type %q, errors %q", got, errs)
	}
}
