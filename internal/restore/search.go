package restore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dannyjimenez98/validump/internal/backup"
)

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)

	if err == nil {
		return true, nil
	}

	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return false, err
}

func FindBackupByPath(path string) error {
	if exists, err := pathExists(path); !exists {
		if err != nil {
			return fmt.Errorf("check path to backup: %w", err)
		}
		return fmt.Errorf("invalid path passed in argument: %s does not exists", path)
	}

	backupInstanceDir := filepath.Dir(path)
	backup, err := ReadManifest(backupInstanceDir)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}

	if err := VerifyBackup(backupInstanceDir, backup); err != nil {
		return fmt.Errorf("verify backup: %w", err)
	}

	if path != getFilename(backupInstanceDir, backup) {
		return fmt.Errorf("provided path from argument does not match the path in the manifest")
	}

	return nil
}

func FindBackupByID(backupID string, dbBackupDir string) (string, error) {
	pattern := filepath.Join(dbBackupDir, "*_"+backupID)
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return "", err
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("backupID '%s' could not found in %s", backupID, dbBackupDir)
	case 1:
		backupInstanceDir := matches[0]
		backupInfo, err := ReadManifest(backupInstanceDir)
		if err != nil {
			return "", fmt.Errorf("read manifest json file: %w", err)
		}

		if err := VerifyBackup(backupInstanceDir, backupInfo); err != nil {
			return "", fmt.Errorf("verify backup file: %w", err)
		}

		return getFilename(backupInstanceDir, backupInfo), nil
	default:
		return "", fmt.Errorf("multiple instances of backupID '%s': %v", backupID, matches)
	}
}

func FindLatestBackup(dbBackupDir string) (string, error) {
	type backupInstance struct {
		timestamp string
		id        string
		dirName   string
		manifest  *backup.Manifest
	}

	backupInstances, err := os.ReadDir(dbBackupDir)
	if err != nil {
		return "", fmt.Errorf("read directory %s: %w", dbBackupDir, err)
	}

	group := []backupInstance{}

	for _, instance := range slices.Backward(backupInstances) {
		if !instance.IsDir() {
			continue
		}

		timestamp, id, ok := strings.Cut(instance.Name(), "_")
		if !ok {
			continue
		}

		timestampFormat := "2006-01-02T15-04-05Z"
		if _, err = time.Parse(timestampFormat, timestamp); err != nil {
			continue
		}

		backupInstanceDir := filepath.Join(dbBackupDir, instance.Name())

		backupInfo, err := ReadManifest(backupInstanceDir)
		if err != nil {
			continue
		}

		if err := VerifyBackup(backupInstanceDir, backupInfo); err != nil {
			continue
		}

		if backupInfo.CreatedAt.Format(timestampFormat) != timestamp {
			continue
		}

		if len(group) == 0 || slices.IndexFunc(group, func(instance backupInstance) bool {
			return instance.timestamp == timestamp && instance.id != id
		}) != -1 {
			group = append(group, backupInstance{
				timestamp: timestamp,
				id:        id,
				dirName:   backupInstanceDir,
				manifest:  backupInfo,
			})
		} else {
			break
		}
	}

	if len(group) == 0 {
		return "", fmt.Errorf("restorable backup not found")
	}

	slices.SortFunc(group, func(a, b backupInstance) int {
		if cmp := b.manifest.CreatedAt.Compare(a.manifest.CreatedAt); cmp != 0 {
			return cmp
		}

		// compare lexicographically if CreatedAt same for both a and b
		return strings.Compare(filepath.Base(a.dirName), filepath.Base(b.dirName))
	})

	return getFilename(group[0].dirName, group[0].manifest), nil
}

func ReadManifest(backupInstanceDir string) (*backup.Manifest, error) {
	filename := filepath.Join(backupInstanceDir, "manifest.json")
	manifestFileData, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read manifest json file: %w", err)
	}

	backupInfo := backup.Manifest{}
	if err := json.Unmarshal(manifestFileData, &backupInfo); err != nil {
		return nil, fmt.Errorf("load data from 'manifest.json': %w", err)
	}

	files := backupInfo.Files
	if len(files) == 0 {
		return nil, fmt.Errorf("no backup files found in the manifest.json file")
	}

	return &backupInfo, nil

}

func VerifyFile(backupDataPath string, manifest backup.BackupFile) error {
	f, err := os.Open(backupDataPath)
	if err != nil {
		return fmt.Errorf("open backup file: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("get file info: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("'%s' is a non-regular file", f.Name())
	}

	if info.Size() != manifest.SizeBytes {
		return fmt.Errorf("size of '%s' does not match its recorded size in the manifest file", f.Name())
	}

	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return fmt.Errorf("hash '%s': %w", f.Name(), err)
	}

	if size != manifest.SizeBytes {
		return fmt.Errorf("size mismatch after hash of '%s'", f.Name())
	}

	if hex.EncodeToString(h.Sum(nil)) != manifest.Checksum {
		return fmt.Errorf("checksum verification failed for file '%s'", f.Name())
	}

	return nil
}

func VerifyBackup(backupInstanceDir string, backup *backup.Manifest) error {
	if backup.Status != "success" {
		return fmt.Errorf("backup is incomplete")
	}

	files := backup.Files

	for _, file := range files {
		backupDataPath := filepath.Join(backupInstanceDir, file.RelativePath)
		if err := VerifyFile(backupDataPath, file); err != nil {
			return fmt.Errorf("verify backup file: %w", err)
		}
	}

	return nil
}

func getFilename(backupInstanceDir string, backup *backup.Manifest) string {
	// There should only be one backup per instance directory,
	// so each file in a valid uncompressed directory backup will return
	// the same directory path.
	file := backup.Files[0]

	base := file.RelativePath
	if backup.Format == "directory" && !backup.IsCompressed {
		base = filepath.Dir(file.RelativePath)
	}

	return filepath.Join(backupInstanceDir, base)
}
