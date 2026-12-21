package watch

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/markrobsonai/machine_report/internal/config"
	"github.com/markrobsonai/machine_report/internal/perm"
	"github.com/markrobsonai/machine_report/internal/report"
)

const (
	defaultInterval = 500 * time.Millisecond
	debounce        = 300 * time.Millisecond
)

// ProcessFile loads JSON at path and generates the report zip.
func ProcessFile(cfg *config.Config, path string) (string, error) {
	rep, err := report.Load(path)
	if err != nil {
		return "", err
	}
	return report.Generate(rep, cfg, report.GenerateOptions{
		BaseDir: filepath.Dir(path),
	})
}

// Loop watches cfg.WatchFile and generates a report whenever a new valid
// JSON document is written to that path.
func Loop(ctx context.Context, cfg *config.Config, interval time.Duration) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}
	if cfg.WatchFile == "" {
		return fmt.Errorf("watchFile is required")
	}
	if interval <= 0 {
		interval = defaultInterval
	}
	if err := os.MkdirAll(filepath.Dir(cfg.WatchFile), perm.OwnerRWXGroupRXOtherRX); err != nil {
		return fmt.Errorf("create watch directory: %w", err)
	}

	fmt.Fprintf(os.Stdout, "machine_report: watching %s\n", cfg.WatchFile)
	var lastHash string

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		hash, ok, err := stableHash(cfg.WatchFile)
		if err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "machine_report: watch: %v\n", err)
		}
		if ok && hash != lastHash {
			lastHash = hash
			zipPath, genErr := ProcessFile(cfg, cfg.WatchFile)
			if genErr != nil {
				fmt.Fprintf(os.Stderr, "machine_report: generate: %v\n", genErr)
			} else {
				fmt.Fprintf(os.Stdout, "machine_report: wrote %s\n", zipPath)
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

func stableHash(path string) (string, bool, error) {
	first, err := fileHash(path)
	if err != nil {
		return "", false, err
	}
	time.Sleep(debounce)
	second, err := fileHash(path)
	if err != nil {
		return "", false, err
	}
	if first != second {
		return "", false, nil
	}
	return first, true, nil
}

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
