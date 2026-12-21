package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	if err := requireImagePath("companyLogo", c.CompanyLogo); err != nil {
		return err
	}
	if err := requireImagePath("passImage", c.PassImage); err != nil {
		return err
	}
	if err := requireImagePath("failImage", c.FailImage); err != nil {
		return err
	}
	if c.WatchFile == "" {
		return fmt.Errorf("watchFile is required")
	}
	return nil
}

func requireImagePath(field, path string) error {
	if path == "" {
		return fmt.Errorf("%s is required", field)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg":
		return nil
	default:
		return fmt.Errorf("%s must end in .png or .jpg", field)
	}
}
