package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/surikata3k/sshm/internal/sshconfig"
)

// run executes sshm with args against cfgPath and returns stdout.
func run(t *testing.T, cfgPath string, args ...string) (string, error) {
	t.Helper()
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w
	root := NewRoot()
	root.SetArgs(append([]string{"--config", cfgPath}, args...))
	err := root.Execute()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return string(out), err
}

func TestHostLifecycle(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config")

	if _, err := run(t, cfg, "add", "web1", "-H", "10.0.0.1", "-u", "admin", "-p", "2222", "--tags", "prod,web", "--fav"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, cfg, "add", "web1", "-H", "x"); err == nil {
		t.Error("duplicate add accepted")
	}
	if _, err := run(t, cfg, "add", "bad", "-p", "99999"); err == nil {
		t.Error("invalid port accepted")
	}
	if _, err := run(t, cfg, "edit", "web1", "--user", "root", "--rename", "web-prod", "-o", "ServerAliveInterval=30"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, cfg, "cp", "web-prod", "web2"); err != nil {
		t.Fatal(err)
	}

	out, err := run(t, cfg, "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var hosts []sshconfig.HostInfo
	if err := json.Unmarshal([]byte(out), &hosts); err != nil {
		t.Fatalf("bad json %q: %v", out, err)
	}
	if len(hosts) != 2 || hosts[0].Alias != "web-prod" || hosts[0].User != "root" || hosts[0].Port != "2222" || !hosts[0].Favorite {
		t.Fatalf("unexpected hosts: %+v", hosts)
	}

	if out, _ := run(t, cfg, "list", "--tag", "nope"); !strings.Contains(out, "No hosts") {
		t.Errorf("tag filter: %q", out)
	}

	if _, err := run(t, cfg, "rm", "web2"); err != nil {
		t.Fatal(err)
	}
	out, _ = run(t, cfg, "show", "web-prod")
	if !strings.Contains(out, "ServerAliveInterval 30") || !strings.Contains(out, "HostName 10.0.0.1") {
		t.Errorf("show output: %q", out)
	}

	// Undo the removal from the newest backup.
	if _, err := run(t, cfg, "backup", "restore"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, cfg, "show", "web2"); err != nil {
		t.Errorf("web2 not restored: %v", err)
	}
}
