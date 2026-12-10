package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/dannyjimenez98/validump/internal/config"
	"github.com/dannyjimenez98/validump/internal/restore"
	"github.com/spf13/cobra"
)

// newRestoreCmd represents the restore command
func newRestoreCmd(cfg *App) *cobra.Command {
	opts := restore.Options{}
	var (
		dbalias  string
		latest   bool
		backupID string
	)
	var restoreCmd = &cobra.Command{
		Use:   "restore <dbalias> [backupFile]",
		Short: "Restore a database backup",
		Long:  ``,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			dbalias = args[0]
			if !cfg.ViperConfig.IsSet("databases." + dbalias) {
				return fmt.Errorf("database alias '%s' not found", dbalias)
			}
			return validateRestoreCmd(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			backupRootDir := cfg.ViperConfig.GetString("backup_dir")
			if backupRootDir == "" {
				home, err := os.UserHomeDir()
				if err != nil {
					return fmt.Errorf("get user home directory: %w", err)
				}
				backupRootDir = filepath.Join(home, "validump")
			}

			dbBackupDir := filepath.Join(backupRootDir, dbalias)
			if exists, _ := pathExists(dbBackupDir); !exists {
				return fmt.Errorf("'%s' backup directory not found: path does not exist: %s", dbalias, dbBackupDir)
			}

			dbCfg, err := config.LoadDB(cfg.ViperConfig, dbalias)
			if err != nil {
				return fmt.Errorf("get config for database '%s': %w", dbalias, err)
			}

			var backupInstanceDir string

			switch {
			case len(args) == 2:
				pathArg := args[1]
				if exists, err := pathExists(pathArg); !exists {
					if err != nil {
						return fmt.Errorf("check path to backup: %w", err)
					}
					return fmt.Errorf("invalid path passed in argument: %s does not exists", pathArg)
				}
				backupInstanceDir = pathArg
			case cmd.Flags().Changed("latest"):
				backupInstanceDir, err = restore.FindLatestBackup(dbBackupDir)
				if err != nil {
					return err
				}
			case cmd.Flags().Changed("id"):
				backupInstanceDir, err = restore.FindBackupByID(backupID, dbBackupDir)
				if err != nil {
					return err
				}
			}

			fmt.Println("backup instance path: ", backupInstanceDir)
			svc := restore.NewService(dbalias, dbCfg, backupInstanceDir, opts)

			return svc.Restore(cmd.Context())
		},
	}

	restoreCmd.Flags().DurationVarP(&opts.Timeout, "timeout", "t", 0, "maximum duration before timeout, e.g. 30s, 10m, 1h30m (default: 0 - timeout disabled)")
	restoreCmd.Flags().BoolVar(&latest, "latest", false, "restore most recent backup")
	restoreCmd.Flags().StringVar(&backupID, "id", "", "restore backup file by its backup ID")

	return restoreCmd
}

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

func validateRestoreCmd(cmd *cobra.Command, args []string) error {
	if len(args) > 2 {
		return fmt.Errorf("too many arguments passed - expected between 1 and 2, but found %d", len(args))
	}

	// track how many backup file selectors passed in command line (explicit backup file, id, latest)
	selectors := 0

	id, err := cmd.Flags().GetString("id")
	if err != nil {
		return fmt.Errorf("get value of '--id' flag: %w", err)
	}

	if cmd.Flags().Changed("id") {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("'--id' must be followed by a valid backup ID and cannot be empty")
		}
		selectors++
	}

	latest, err := cmd.Flags().GetBool("latest")
	if err != nil {
		return fmt.Errorf("'--latest' flag: %w", err)
	}

	if latest {
		selectors++
	}

	if len(args) == 2 {
		if strings.TrimSpace(args[1]) == "" {
			return fmt.Errorf("backup path argument cannot be empty unless a selector flag is passed")
		}
		selectors++
	}

	if selectors != 1 {
		return fmt.Errorf("exactly one selector must be specified: [ filepath | --id <backupID> | --latest ]")
	}

	return nil
}
