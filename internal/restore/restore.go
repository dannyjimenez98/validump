package restore

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/dannyjimenez98/validump/internal/databases/postgres"
	"github.com/dannyjimenez98/validump/internal/utils"
)

func (svc *Service) Restore(ctx context.Context) error {
	dbalias := svc.alias
	db := svc.db
	opts := svc.opts
	backupInfo := svc.manifest

	backupDataFile := svc.backupDataFile

	var args []string
	var restoreExec string
	var restoreFunc func(context.Context, string, []string, io.Reader) error

	switch db.Engine {
	case "postgres":
		// shared args between psql and pg_restore
		args = []string{
			"-h", db.Host,
			"-p", strconv.Itoa(int(db.Port)),
			"-U", db.User,
			"-d", db.DBName,

			"--single-transaction",
		}

		restoreExec = "pg_restore"

		var optArgs []string
		optArgs = []string{
			"-c", // clean
			"--if-exists",
			"--verbose",
		}

		if backupInfo.Format == "plain" {
			restoreExec = "psql"
			optArgs = []string{
				"--no-psqlrc",
				"--set", "ON_ERROR_STOP=on",

				"-f", "-",
			}
		}

		args = append(args, optArgs...)
		restoreFunc = postgres.Restore
	default:
		return fmt.Errorf("unsupported database: %s ('%s')", db.Engine, dbalias)
	}

	if opts.Timeout < 0 {
		return fmt.Errorf("timeout value cannot be negative")
	}

	restoreCtx := ctx
	if opts.Timeout > 0 {
		var cancel context.CancelFunc
		restoreCtx, cancel = context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
	}

	f, err := os.Open(backupDataFile)
	if err != nil {
		return fmt.Errorf("open compress backup file: %w", err)
	}
	defer f.Close()

	var reader io.Reader

	reader = f

	path := backupDataFile
	if backupInfo.IsCompressed {
		zr, err := gzip.NewReader(f)
		if err != nil {
			return fmt.Errorf("initialize gzip reader: %w", err)
		}
		defer zr.Close()

		reader = zr

		if backupInfo.Format == "directory" {
			temp, err := os.MkdirTemp(filepath.Dir(backupDataFile), ".temp-backup_*")
			if err != nil {
				return fmt.Errorf("make temp directory: %w", err)
			}
			defer os.RemoveAll(temp)

			if err := utils.Extract(restoreCtx, temp, reader); err != nil {
				return fmt.Errorf("extract archived backup: %w", err)
			}

			path = temp
		} else {
			path = ""
		}
	}

	if path != "" {
		args = append(args, path)
	}

	if err := restoreFunc(restoreCtx, restoreExec, args, reader); err != nil {
		return fmt.Errorf("restore database '%s': %w", dbalias, err)
	}

	return nil
}
