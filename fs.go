package dotbox

import (
	"errors"
	"os"
)

// mkdirAllList calls [os.MkdirAll] on all passed directories and returns a joined error of all those calls.
func mkdirAllList(perm os.FileMode, dirs ...string) error {
	var errs error

	for _, dir := range dirs {
		errs = errors.Join(errs, os.MkdirAll(dir, perm))
	}

	return errs
}
