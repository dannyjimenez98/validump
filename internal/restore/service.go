package restore

import (
	"time"

	"github.com/dannyjimenez98/validump/internal/config"
)

type Options struct {
	Timeout time.Duration
}

type Service struct {
	alias             string
	db                config.DBConfig
	backupInstanceDir string
	opts              Options
}

func NewService(alias string, cfg config.DBConfig, backupInstanceDir string, opts Options) *Service {
	return &Service{
		alias:             alias,
		db:                cfg,
		backupInstanceDir: backupInstanceDir,
		opts:              opts,
	}
}
