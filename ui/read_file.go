package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// maxFileSize caps what an item may hold; signing files are kilobytes.
const maxFileSize = 8 << 20

func readLimited(path string) ([]byte, error) { return readCapped(path, maxFileSize) }

// readCapped reads the file at path, refusing folders and files over limit
// bytes.
func readCapped(path string, limit int64) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if fi.IsDir() {
		return nil, errors.New("folders can't be added, only files")
	}

	if !fi.Mode().IsRegular() {
		return nil, errors.New("only regular files can be added")
	}
	if fi.Size() > limit {
		return nil, fmt.Errorf("the file is larger than %d MB", limit>>20)
	}

	f, err := os.Open(path) //nolint:gosec // G304: path is a file the user picked or dropped
	if err != nil {
		return nil, err
	}

	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, limit+1)) // it may have grown since Stat
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("the file is larger than %d MB", limit>>20)
	}

	return data, err
}
