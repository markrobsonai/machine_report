package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	body := `{
		"companyLogo": "assets/company_logo.png",
		"passImage": "assets/pass.png",
		"failImage": "assets/fail.png",
		"futureSetting": true
	}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CompanyLogo != "assets/company_logo.png" {
		t.Fatalf("companyLogo = %q", cfg.CompanyLogo)
	}
	if cfg.PassImage != "assets/pass.png" {
		t.Fatalf("passImage = %q", cfg.PassImage)
	}
	if cfg.FailImage != "assets/fail.png" {
		t.Fatalf("failImage = %q", cfg.FailImage)
	}
}

func TestLoadMissingField(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"companyLogo":"a.png","passImage":"b.png"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for missing failImage")
	}
}
