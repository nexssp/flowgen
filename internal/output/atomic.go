package output

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func WriteAtomic(path string, data []byte) error {
	if path == "" {
		return errors.New("output path is required")
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}
	directory := filepath.Dir(absolutePath)
	file, err := os.CreateTemp(directory, ".nflowgen-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary output beside %q: %w", path, err)
	}
	temporaryPath := file.Name()
	removeTemporary := true
	defer func() {
		if removeTemporary {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := file.Chmod(0o644); err != nil {
		_ = file.Close()
		return fmt.Errorf("set generated file permissions: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("write generated source: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync generated source: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close generated source: %w", err)
	}
	if err := os.Rename(temporaryPath, absolutePath); err != nil {
		return fmt.Errorf("replace generated file %q: %w", path, err)
	}
	removeTemporary = false
	return nil
}
