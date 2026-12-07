package gopkg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Lister runs `go list -json -e` for the given import paths and returns what
// it printed. It is a function so that a test can stand in for the toolchain.
type Lister func(paths ...string) ([]byte, error)

// GoList is the Lister that runs the go command in dir. An empty dir runs it
// where the process is; outside a module it still lists the standard library.
func GoList(dir string) Lister { return GoListEnv(dir, nil) }

// GoListEnv is GoList with the go command started in env, as exec.Cmd.Env
// reads it. A nil env is the process's own.
func GoListEnv(dir string, env []string) Lister {
	return func(paths ...string) ([]byte, error) {
		cmd := exec.Command("go", append([]string{"list", "-json", "-e"}, paths...)...)
		cmd.Dir = dir
		cmd.Env = env
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				return nil, fmt.Errorf("%w: %s", err, msg)
			}
			return nil, err
		}
		return out, nil
	}
}

// listed is the part of go list's JSON this package reads.
type listed struct {
	ImportPath string
	Name       string
	Dir        string
	GoFiles    []string
	CgoFiles   []string
	Export     string
	Error      *struct{ Err string }
}

// Load asks lister about paths in one call and returns what it found, by
// import path. go list prints one JSON object per package with nothing between
// them, so they are decoded in a loop.
func Load(lister Lister, paths ...string) (map[string]Info, error) {
	out, err := lister(paths...)
	if err != nil {
		return nil, fmt.Errorf("cannot list %s: %w", strings.Join(paths, ", "), err)
	}
	infos := make(map[string]Info, len(paths))
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var l listed
		if err := dec.Decode(&l); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("cannot read the listing of %s: %w", strings.Join(paths, ", "), err)
		}
		info := Info{
			ImportPath: l.ImportPath,
			Name:       l.Name,
			Dir:        l.Dir,
			GoFiles:    append(append([]string(nil), l.GoFiles...), l.CgoFiles...),
			Export:     l.Export,
		}
		if l.Error != nil {
			info.Err = l.Error.Err
		}
		infos[l.ImportPath] = info
	}
	return infos, nil
}
