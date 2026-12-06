package checker_test

import (
	"strings"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// Whisker keeps refusing a member written with a capital, and the spelling it
// suggests is the one that builds: an acronym is lowercased with the rest of
// its run (codegen then matches it to the Go name).
func TestWhiskerRefusesACapitalisedGoMemberAndSuggestsTheLowercaseSpelling(t *testing.T) {
	tests := []struct {
		pkg, member, want string
	}{
		{"time", "RFC3339", "so write rfc3339"},
		{"encoding/json", "HTMLEscape", "so write htmlEscape"},
		{"net/http", "URLFor", "so write urlFor"},
		{"strings", "ToUpper", "so write toUpper"},
	}
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			name := tt.pkg[strings.LastIndex(tt.pkg, "/")+1:]
			src := "import go \"" + tt.pkg + "\"\n\nx := " + name + "." + tt.member + "\n"
			got := effectErrs(t, dialect.Whisker, src)
			if !strings.Contains(got, tt.want) {
				t.Errorf("errors %q, want %q", got, tt.want)
			}
		})
	}
}
