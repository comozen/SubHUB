package danmaku

import (
	"fmt"
	"os"
	"path/filepath"
)

// WriteAtomically writes data to path using a temp file + rename strategy.
// The temp file is validated for length and removed on failure.
func WriteAtomically(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp := filepath.Join(dir, fmt.Sprintf(".%s.tmp", filepath.Base(path)))
	defer os.Remove(tmp)

	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	fi, err := os.Stat(tmp)
	if err != nil {
		return fmt.Errorf("stat temp file: %w", err)
	}
	if fi.Size() != int64(len(data)) {
		return fmt.Errorf("temp file size mismatch: wrote %d, got %d", len(data), fi.Size())
	}
	if _, err := os.Stat(path); err == nil {
		// Target exists: atomic replace
		return os.Rename(tmp, path)
	}
	// Target does not exist: simple move
	return os.Rename(tmp, path)
}