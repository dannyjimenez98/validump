package restore

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/dannyjimenez98/validump/internal/databases/postgres"
)

func (svc *Service) Restore(ctx context.Context) error {
	dbalias := svc.alias
	db := svc.db
	opts := svc.opts

	backupDataFile := svc.backupDataFile

	var args []string
	var restoreExec string
	var restoreFunc func(context.Context, string, []string) error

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
		ext := filepath.Ext(backupDataFile)

		restoreExec = "pg_restore"

		var optArgs []string
		optArgs = []string{
			"-c", // clean
			"--if-exists",
			"--verbose",

			// keep as final argument in command
			backupDataFile,
		}

		if ext == ".sql" {
			restoreExec = "psql"
			optArgs = []string{
				"--no-psqlrc",
				"--set", "ON_ERROR_STOP=on",

				"-f", backupDataFile,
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

	if err := restoreFunc(restoreCtx, restoreExec, args); err != nil {
		return fmt.Errorf("restore database '%s': %w", dbalias, err)
	}

	return nil
}
