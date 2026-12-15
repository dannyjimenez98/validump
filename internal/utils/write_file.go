package utils

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteAtomicFile creates a complete backup file without overwriting an existing file.
// Data is written to a temporary file in the same directory as backupDataDest
// before being committed at backupDataDest.
func WriteAtomicFile(backupDataDest string, write func(io.Writer) error) error {
	tempFile, err := os.CreateTemp(filepath.Dir(backupDataDest), "."+filepath.Base(backupDataDest)+".*.temp")
	if err != nil {
		return fmt.Errorf("create temporary backup location: %w", err)
	}
	closed := false
	defer func() {
		if !closed {
			tempFile.Close()
		}

		os.Remove(tempFile.Name())
	}()

	if err := write(tempFile); err != nil {
		return fmt.Errorf("write backup file: %w", err)
	}

	syncErr := tempFile.Sync()
	closeErr := tempFile.Close()
	closed = true

	if err := errors.Join(syncErr, closeErr); err != nil {
		return fmt.Errorf("sync backup file: %w", err)
	}

	// rename using Link instead of Rename because Link fails if new path already exists
	// not compatible with exFAT
	if err := os.Link(tempFile.Name(), backupDataDest); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("destination already exists: %w", err)
		}

		return fmt.Errorf("commit backup: %w", err)
	}

	parentDirFile, err := os.Open(filepath.Dir(backupDataDest))
	if err != nil {
		return fmt.Errorf("backup committed, open parent directory: %w", err)
	}

	syncErr = parentDirFile.Sync()
	closeErr = parentDirFile.Close()

	if err := errors.Join(syncErr, closeErr); err != nil {
		return fmt.Errorf("backup committed, sync parent directory: %w", err)
	}

	return nil
}
