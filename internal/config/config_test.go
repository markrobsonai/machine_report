package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/markrobsonai/machine_report/internal/perm"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	body := `{
		"companyLogo": "assets/company_logo.png",
		"passImage": "assets/pass.png",
		"failImage": "assets/fail.png",
		"watchFile": "inbox/report.json",
		"futureSetting": true
	}`
	if err := os.WriteFile(path, []byte(body), perm.OwnerRWGroupROtherR); err != nil {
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
	if cfg.WatchFile != "inbox/report.json" {
		t.Fatalf("watchFile = %q", cfg.WatchFile)
	}
}

func TestLoadMissingField(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"companyLogo":"a.png","passImage":"b.png","failImage":"c.png"}`), perm.OwnerRWGroupROtherR); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for missing watchFile")
	}
}
