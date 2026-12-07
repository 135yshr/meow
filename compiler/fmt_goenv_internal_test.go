package compiler

import (
	"slices"
	"strings"
	"testing"
)

// [1] The Go commands `meow fmt` runs stay off the network: no module is
// fetched, no toolchain is downloaded, and go.mod is settled from the module
// cache. A GOFLAGS the user already set is kept, with -mod=mod added to it.
func TestFmtGoEnvStaysOffTheNetwork(t *testing.T) {
	tests := []struct {
		name string
		base []string
		want []string
	}{
		{"none set", []string{"PATH=/bin"},
			[]string{"PATH=/bin", "GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS=-mod=mod"}},
		{"keeps the user's GOFLAGS", []string{"GOFLAGS=-modcacherw -count=1"},
			[]string{"GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS=-modcacherw -count=1 -mod=mod"}},
		{"overrides the user's proxy and toolchain", []string{"GOPROXY=https://p.example", "GOTOOLCHAIN=auto"},
			[]string{"GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS=-mod=mod"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := offlineGoEnv(tt.base)
			if !slices.Equal(settled(got), settled(tt.want)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// settled keeps the winning (last) entry of each variable, sorted: a later
// entry overrides an earlier one when the command is started.
func settled(env []string) []string {
	last := map[string]string{}
	for _, kv := range env {
		if name, _, ok := strings.Cut(kv, "="); ok {
			last[name] = kv
		}
	}
	out := make([]string, 0, len(last))
	for _, kv := range last {
		out = append(out, kv)
	}
	slices.Sort(out)
	return out
}
