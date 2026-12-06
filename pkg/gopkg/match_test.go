package gopkg_test

import (
	"slices"
	"testing"

	"github.com/135yshr/meow/pkg/gopkg"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		name       string
		written    string
		names      []string
		pick       string
		candidates []string
	}{
		{"exact spelling", "toUpper", []string{"ToUpper", "ToLower"}, "ToUpper", nil},
		{"acronym picks the one name", "rfc3339", []string{"RFC3339", "RFC3339Nano", "RFC1123"}, "RFC3339", nil},
		{"acronym inside a name", "htmlEscape", []string{"HTMLEscape", "HTMLEscapeString", "Marshal"}, "HTMLEscape", nil},
		{"meow underscores acronym", "html_escape", []string{"HTMLEscape", "Marshal"}, "HTMLEscape", nil},
		{"meow underscores plain", "new_from_config", []string{"NewFromConfig", "New"}, "NewFromConfig", nil},
		// Starts Green: the exact spelling is tried before folding.
		{"exact wins, first letter", "foo", []string{"Foo", "FOO"}, "Foo", nil},
		{"exact wins, all capitals", "fOO", []string{"Foo", "FOO"}, "FOO", nil},
		// Cases 7-9 start Green: the fold already yields nothing for them.
		{"none", "nope", []string{"ToUpper"}, "", nil},
		{"empty written", "", []string{"ToUpper"}, "", nil},
		{"underscore only", "_", []string{"ToUpper"}, "", nil},
		{"no names", "toUpper", nil, "", nil},
		{"go underscores are not removed", "o_rdonly", []string{"O_RDONLY", "O_WRONLY"}, "", nil},
		{"ambiguous lists sorted candidates", "foo", []string{"FOO", "FOo"}, "", []string{"FOO", "FOo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pick, cands := gopkg.Match(tt.written, tt.names)
			if pick != tt.pick || !slices.Equal(cands, tt.candidates) {
				t.Errorf("Match(%q, %v) = %q, %v; want %q, %v", tt.written, tt.names, pick, cands, tt.pick, tt.candidates)
			}
		})
	}
}
