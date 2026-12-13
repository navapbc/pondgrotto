package util

import (
	"errors"
	"os"
	"path/filepath"
)

func PathExists(path string) (bool, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(resolved)

	// Path exists
	if err == nil {
		return true, nil
	}

	// Path definitely does not exist
	if errors.Is(err, os.ErrNotExist) {
		return false, err
	}

	// Unknown condition; probably does not exist
	return false, err
}
