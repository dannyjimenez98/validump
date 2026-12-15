package config

type Config struct {
	BackupRootDir string              `mapstructure:"backup_dir"`
	Databases     map[string]DBConfig `mapstructure:"databases"`
}

type DBConfig struct {
	Engine   string `mapstructure:"engine"`
	Host     string `mapstructure:"host"`
	Port     uint16 `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}
