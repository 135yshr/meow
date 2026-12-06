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
