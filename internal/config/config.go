package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const DefaultPath = "config.json"

// Config holds report-generator settings loaded from config.json.
// Extra JSON fields are ignored so later config keys can be added
// without breaking older loaders.
type Config struct {
	CompanyLogo string `json:"companyLogo"`
	PassImage   string `json:"passImage"`
	FailImage   string `json:"failImage"`
	WatchFile   string `json:"watchFile"`
}

// Load reads and parses the config JSON at path.
func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultPath
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config %s: %w", path, err)
	}
	return &cfg, nil
}

func (c Config) validate() error {
	if c.CompanyLogo == "" {
		return fmt.Errorf("companyLogo is required")
	}
	if c.PassImage == "" {
		return fmt.Errorf("passImage is required")
	}
	if c.FailImage == "" {
		return fmt.Errorf("failImage is required")
	}
	if c.WatchFile == "" {
		return fmt.Errorf("watchFile is required")
	}
	return nil
}
