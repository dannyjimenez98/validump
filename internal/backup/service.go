package backup

import (
	"time"

	"github.com/dannyjimenez98/validump/internal/config"
)

type Options struct {
	Format      string
	Compression bool
	Timeout     time.Duration
}

type Service struct {
	alias       string
	db          config.DBConfig
	dbBackupDir string
	opts        Options
}

func NewService(alias string, cfg config.DBConfig, dbBackupDir string, opts Options) *Service {
	return &Service{
		alias:       alias,
		db:          cfg,
		dbBackupDir: dbBackupDir,
		opts:        opts,
	}
}
