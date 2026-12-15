package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/dannyjimenez98/validump/internal/utils"
)

type BackupFile struct {
	RelativePath      string `json:"relative_path"`
	SizeBytes         int64  `json:"size_bytes"`
	ChecksumAlgorithm string `json:"checksum_algorithm"`
	Checksum          string `json:"checksum"`
}

type Manifest struct {
	Status            string       `json:"status"`
	FailureReason     string       `json:"failure_reason,omitempty"`
	BackupInstanceDir string       `json:"path"`
	BackupID          string       `json:"backup_id"`
	DBAlias           string       `json:"dbalias"`
	Engine            string       `json:"engine"`
	DBName            string       `json:"dbname"`
	Format            string       `json:"format"`
	IsCompressed      bool         `json:"is_compressed"`
	CreatedAt         time.Time    `json:"created_at"`
	Files             []BackupFile `json:"files"`
}

func (svc *Service) NewManifest(
	backupInstanceDir string,
	backupID string,
	timestamp time.Time,
) *Manifest {
	return &Manifest{
		Status:            "incomplete",
		BackupInstanceDir: backupInstanceDir,
		BackupID:          backupID,
		DBAlias:           svc.alias,
		Engine:            svc.db.Engine,
		DBName:            svc.db.DBName,
		Format:            svc.opts.Format,
		IsCompressed:      svc.opts.Compression,
		CreatedAt:         timestamp,
		Files:             []BackupFile{},
	}
}

func (m *Manifest) createManifestJSON(backupInstanceDir string) error {
	manifestPath := filepath.Join(backupInstanceDir, "manifest.json")
	return utils.WriteAtomicFile(manifestPath, func(w io.Writer) error {
		return json.NewEncoder(w).Encode(m)
	})
}

// getBackupFileInfo returns a file's path relative to its backup instance directory,
// size (in bytes), and sha256 checksum.
func getBackupFileInfo(backupInstanceDir string, backupFilePath string) (BackupFile, error) {
	backupFileRelPath, err := filepath.Rel(backupInstanceDir, backupFilePath)
	if err != nil {
		return BackupFile{}, fmt.Errorf("get relative backup file path: %w", err)
	}

	f, err := os.Open(backupFilePath)
	if err != nil {
		return BackupFile{}, fmt.Errorf("open backup file: %w", err)
	}
	defer f.Close()

	h := sha256.New()

	size, err := io.Copy(h, f)
	if err != nil {
		return BackupFile{}, fmt.Errorf("write file hash: %w", err)
	}

	checksum := hex.EncodeToString(h.Sum(nil))

	return BackupFile{
		RelativePath:      filepath.ToSlash(backupFileRelPath),
		SizeBytes:         size,
		ChecksumAlgorithm: "sha256",
		Checksum:          checksum,
	}, nil
}

func collectBackupFiles(backupInstanceDir string, backupDataPath string) ([]BackupFile, error) {
	backupFiles := []BackupFile{}

	if err := filepath.WalkDir(backupDataPath, func(entryPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf("nonregular file: %s", entryPath)
		}

		backupFile, err := getBackupFileInfo(backupInstanceDir, entryPath)
		if err != nil {
			return fmt.Errorf("get backup file info: %w", err)
		}

		backupFiles = append(backupFiles, backupFile)

		return nil
	}); err != nil {
		return nil, err
	}

	return backupFiles, nil
}
