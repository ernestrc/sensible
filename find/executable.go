package find

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	multierr "github.com/ernestrc/go-multierror"
)

// ErrNotFound is returned (wrapped) by Executable when the named
// executable is not present in any PATH directory. Callers iterating
// over candidate names should use errors.Is to skip to the next
// candidate rather than treating this as a fatal error.
var ErrNotFound = errors.New("executable not found in path")

var basePath = []string{"/usr/local/bin", "/usr/bin", "/usr/sbin", "/bin"}

// searchPath returns the directories to scan, read from $PATH at call
// time so callers observe environment changes made after package init
// (e.g. a GUI process that repairs a stripped session PATH).
func searchPath() []string {
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return basePath
	}
	return strings.Split(pathEnv, ":")
}

func isExecutable(f os.FileMode) bool {
	return f.Perm()|0111 != 0
}

func isRegularOrSymlink(mode os.FileMode) bool {
	return mode.IsRegular() || mode&os.ModeSymlink != 0
}

// Executable finds the given executable in the host. It returns the executable's
// path or an error if the given executable could not be found on the host along
// with any errors incurred while reading the directories in PATH. When the
// executable is simply absent the returned error wraps ErrNotFound.
func Executable(name string) (execPath string, ret error) {
	if name == "" {
		ret = errors.New("invalid argument: empty name")
		return
	}

	for _, dir := range searchPath() {
		files, err := os.ReadDir(dir)
		if err != nil {
			if !os.IsNotExist(err) && !os.IsPermission(err) {
				ret = multierr.Append(ret, err)
			}
			continue
		}
		for _, entry := range files {
			if isRegularOrSymlink(entry.Type()) &&
				isExecutable(entry.Type()) &&
				entry.Name() == name {
				execPath = path.Join(dir, name)
				ret = nil
				return
			}
		}
	}
	ret = multierr.Append(ret, fmt.Errorf("%q: %w", name, ErrNotFound))
	return
}
