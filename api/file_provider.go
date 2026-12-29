package api

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const maxConfigFileBytes = 4 << 20

// FileConfigProvider implements file based configuration storage
type FileConfigProvider string

// Load loads file data or returns empty data if it does not exist
func (f FileConfigProvider) Load() ([]byte, error) {
	fd, err := os.Open(string(f))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer fd.Close()
	return io.ReadAll(io.LimitReader(fd, maxConfigFileBytes))
}

// Save stores data atomically to the file using write + sync + rename.
func (f FileConfigProvider) Save(data []byte) error {
	target := string(f)
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, filepath.Base(target)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// BackupCorrupt moves a corrupted config file aside to a timestamped backup path.
func (f FileConfigProvider) BackupCorrupt() (string, error) {
	src := string(f)
	backup := fmt.Sprintf("%s.corrupt-%s", src, time.Now().UTC().Format("20060102T150405.000000000Z"))
	if err := os.Rename(src, backup); err != nil {
		return "", err
	}
	return backup, nil
}
