package sshconfig

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// MaxBackups is the number of backups kept next to the config file.
const MaxBackups = 10

// DefaultPath returns the path of the user's ssh client config (~/.ssh/config).
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh", "config"), nil
}

// Load reads and parses the config at path. A missing file yields an empty config.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Parse(""), nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(string(data)), nil
}

// Save writes cfg to path atomically. If the file already exists, a
// timestamped backup is created first and old backups are pruned.
func Save(path string, cfg *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil {
		if string(old) == cfg.String() {
			return nil // nothing changed
		}
		backup := fmt.Sprintf("%s.sshm-%s.bak", path, time.Now().Format("20060102-150405.000"))
		if err := os.WriteFile(backup, old, 0o600); err != nil {
			return fmt.Errorf("creating backup: %w", err)
		}
		pruneBackups(path)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-sshm-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(cfg.String()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Backups lists existing backups of path, newest first.
func Backups(path string) []string {
	matches, _ := filepath.Glob(path + ".sshm-*.bak")
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))
	return matches
}

func pruneBackups(path string) {
	b := Backups(path)
	for i := MaxBackups; i < len(b); i++ {
		if strings.HasSuffix(b[i], ".bak") {
			os.Remove(b[i])
		}
	}
}
