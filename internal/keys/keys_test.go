package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func writeKey(t *testing.T, dir, name, comment string) {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sp, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sp))) + " " + comment + "\n"
	if err := os.WriteFile(filepath.Join(dir, name+".pub"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()
	writeKey(t, dir, "id_ed25519", "me@laptop")
	os.WriteFile(filepath.Join(dir, "garbage.pub"), []byte("not a key"), 0o644)

	ks, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ks) != 1 {
		t.Fatalf("want 1 key, got %d", len(ks))
	}
	k := ks[0]
	if k.Name != "id_ed25519" || k.Type != "ssh-ed25519" || k.Comment != "me@laptop" || k.PrivatePath == "" {
		t.Errorf("unexpected key: %+v", k)
	}
	if !strings.HasPrefix(k.Fingerprint, "SHA256:") {
		t.Errorf("fingerprint = %q", k.Fingerprint)
	}
}

func TestCopyIDCmd(t *testing.T) {
	dir := t.TempDir()
	writeKey(t, dir, "k", "c")
	cmd, err := CopyIDCmd("ssh", []string{"-F", "cfg", "web1"}, filepath.Join(dir, "k.pub"))
	if err != nil {
		t.Fatal(err)
	}
	args := cmd.Args[1:]
	if args[0] != "-F" || args[2] != "web1" || !strings.Contains(args[3], "authorized_keys") {
		t.Errorf("unexpected args %q", args)
	}
	if _, err := CopyIDCmd("ssh", []string{"h"}, filepath.Join(dir, "k")); err == nil {
		t.Error("private/invalid key accepted as public key")
	}
}

func TestGenerateRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	writeKey(t, dir, "exists", "c")
	if _, err := GenerateCmd(GenerateOptions{Path: filepath.Join(dir, "exists")}); err == nil {
		t.Error("expected error for existing key")
	}
}
