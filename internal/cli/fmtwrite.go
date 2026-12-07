package cli

import (
	"os"
	"path/filepath"
)

// renameFile replaces one file with another. A test stands in for it to make
// the replacement fail.
var renameFile = os.Rename

// writeFormatted writes formatted over the file at path, whose text is source,
// and reports whether it wrote anything.
//
// A result equal to the source writes nothing, so the file's modification time
// stays and a build tool watching it sees no change. Otherwise the text goes
// to a temporary file beside the original, with the original's permissions,
// and replaces it in one rename: a write that fails half way leaves the
// original whole, and the temporary file is removed. A symbolic link is
// followed, so the file it points to is replaced and the link stays a link.
func writeFormatted(path, source, formatted string) (wrote bool, err error) {
	if formatted == source {
		return false, nil
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*.tmp")
	if err != nil {
		return false, err
	}
	defer func() {
		if !wrote {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.WriteString(formatted); err != nil {
		return false, err
	}
	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}
	if err := renameFile(tmp.Name(), target); err != nil {
		return false, err
	}
	return true, nil
}
