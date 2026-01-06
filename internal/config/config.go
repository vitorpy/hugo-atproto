package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	HugoDir string       `mapstructure:"hugo_dir"`
	ATProto ATProtoConfig `mapstructure:"atproto"`
	Content ContentConfig `mapstructure:"content"`
	StateFile string     `mapstructure:"state_file"`
}

// ATProtoConfig holds ATProto-specific configuration
type ATProtoConfig struct {
	PDSURL      string `mapstructure:"pds_url"`
	Handle      string `mapstructure:"handle"`
	AppPassword string `mapstructure:"app_password"` // From env
}

// ContentConfig holds content-related configuration
type ContentConfig struct {
	BlogDir   string `mapstructure:"blog_dir"`
	StaticDir string `mapstructure:"static_dir"`
}

// Load reads configuration from file and environment variables
func Load(cfgFile string) (*Config, error) {
	v := viper.New()

	// Set config file
	v.SetConfigFile(cfgFile)

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Override with environment variables
	v.AutomaticEnv()
	v.SetEnvPrefix("ATPROTO")

	// Unmarshal config
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Override app password from environment variable
	if appPassword := os.Getenv("ATPROTO_APP_PASSWORD"); appPassword != "" {
		cfg.ATProto.AppPassword = appPassword
	}

	// Override handle from environment variable
	if handle := os.Getenv("ATPROTO_HANDLE"); handle != "" {
		cfg.ATProto.Handle = handle
	}

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Validate checks that all required configuration fields are present
func (c *Config) Validate() error {
	if c.HugoDir == "" {
		return fmt.Errorf("hugo_dir is required")
	}
	if c.ATProto.PDSURL == "" {
		return fmt.Errorf("atproto.pds_url is required")
	}
	if c.ATProto.Handle == "" {
		return fmt.Errorf("atproto.handle is required (set ATPROTO_HANDLE env var)")
	}
	if c.ATProto.AppPassword == "" {
		return fmt.Errorf("atproto app password is required (set ATPROTO_APP_PASSWORD env var)")
	}
	if c.Content.BlogDir == "" {
		return fmt.Errorf("content.blog_dir is required")
	}
	if c.StateFile == "" {
		return fmt.Errorf("state_file is required")
	}

	return nil
}
