package restore

import (
	"time"

	"github.com/dannyjimenez98/validump/internal/config"
)

type Options struct {
	Timeout time.Duration
}

type Service struct {
	alias          string
	db             config.DBConfig
	backupDataFile string
	opts           Options
}

func NewService(alias string, cfg config.DBConfig, backupDataFile string, opts Options) *Service {
	return &Service{
		alias:          alias,
		db:             cfg,
		backupDataFile: backupDataFile,
		opts:           opts,
	}
}
