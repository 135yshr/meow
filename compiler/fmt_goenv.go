package compiler

import (
	"io"
	"os"
	"os/exec"
	"strings"
)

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

// goCommandEnv is the environment for the Go commands the compiler starts: nil
// for the process's own, or the offline one while formatting.
func (c *Compiler) goCommandEnv() []string {
	if c.offline {
		return offlineGoEnv(os.Environ())
	}
	return nil
}

// goCommand makes a go command to run in dir. A build lets the command say what
// it has to on the screen; formatting is quiet, since a package it cannot read
// only means a source left as it was.
func (c *Compiler) goCommand(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = c.goCommandEnv()
	if c.offline {
		cmd.Stderr = io.Discard
	} else {
		cmd.Stderr = os.Stderr
	}
	return cmd
}
