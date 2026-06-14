package filesystem

import (
	"os"
	"path/filepath"
)

// Filesystem defines the interface for file operations.
// This abstraction allows swapping implementations later (e.g., cloud storage, in-memory FS).
type Filesystem interface {
	// ReadFile reads the entire contents of a file.
	ReadFile(filename string) ([]byte, error)
	// WriteFile writes data to a file, creating it if it doesn't exist.
	WriteFile(filename string, data []byte) error
	// ListDir returns a list of filenames in the given directory.
	ListDir(dir string) ([]string, error)
	// Abs returns the absolute path for a filename.
	Abs(path string) (string, error)
}

// LocalFS implements Filesystem using the standard os package.
type LocalFS struct{}

// NewLocalFS creates a new LocalFS instance.
func NewLocalFS() *LocalFS {
	return &LocalFS{}
}

// ReadFile reads the entire contents of a file from disk.
func (fs *LocalFS) ReadFile(filename string) ([]byte, error) {
	return os.ReadFile(filename)
}

// WriteFile writes data to a file, truncating it if it already exists.
func (fs *LocalFS) WriteFile(filename string, data []byte) error {
	return os.WriteFile(filename, data, 0644)
}

// ListDir returns a list of filenames in the specified directory.
// Only returns files, skipping directories.
func (fs *LocalFS) ListDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

// Abs resolves a path to an absolute path.
func (fs *LocalFS) Abs(path string) (string, error) {
	return filepath.Abs(path)
}
