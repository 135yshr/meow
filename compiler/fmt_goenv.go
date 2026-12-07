package compiler

import "strings"

// offlineGoEnv is the environment the Go commands of `meow fmt` run in, taken
// from environ. Formatting a file must not fetch modules or a toolchain, so
// what the module cache holds is all that is read:
//
//   - GOPROXY=off fetches no module from the network;
//   - GOTOOLCHAIN=local downloads no toolchain;
//   - -mod=mod in GOFLAGS lets go.mod be settled from the cached modules. A
//     GOFLAGS the user set stays, with -mod=mod after it, where it wins.
//
// The entries come last, so they override the same names already in environ.
func offlineGoEnv(environ []string) []string {
	flags := ""
	for _, kv := range environ {
		if v, ok := strings.CutPrefix(kv, "GOFLAGS="); ok {
			flags = v
		}
	}
	flags = strings.TrimSpace(flags + " -mod=mod")
	out := make([]string, 0, len(environ)+3)
	out = append(out, environ...)
	return append(out, "GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS="+flags)
}
