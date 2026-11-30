// Package keys lists, generates and installs SSH key pairs.
package keys

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/crypto/ssh"
)

// Key describes a key pair found in the ssh directory.
type Key struct {
	Name        string `json:"name"`        // file name of the private key
	PrivatePath string `json:"privatePath"` // empty if only the .pub exists
	PublicPath  string `json:"publicPath"`
	Type        string `json:"type"` // e.g. ssh-ed25519
	Bits        int    `json:"bits,omitempty"`
	Comment     string `json:"comment"`
	Fingerprint string `json:"fingerprint"` // SHA256:...
}

// Dir returns ~/.ssh.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh"), nil
}

// List returns the key pairs (identified by their .pub file) in dir.
func List(dir string) ([]Key, error) {
	pubs, err := filepath.Glob(filepath.Join(dir, "*.pub"))
	if err != nil {
		return nil, err
	}
	sort.Strings(pubs)
	var out []Key
	for _, pub := range pubs {
		k, err := Inspect(pub)
		if err != nil {
			continue // not a key (or unreadable); skip silently
		}
		out = append(out, k)
	}
	return out, nil
}

// Inspect parses a public key file.
func Inspect(pubPath string) (Key, error) {
	data, err := os.ReadFile(pubPath)
	if err != nil {
		return Key{}, err
	}
	pk, comment, _, _, err := ssh.ParseAuthorizedKey(data)
	if err != nil {
		return Key{}, fmt.Errorf("%s: %w", pubPath, err)
	}
	k := Key{
		Name:        strings.TrimSuffix(filepath.Base(pubPath), ".pub"),
		PublicPath:  pubPath,
		Type:        pk.Type(),
		Comment:     comment,
		Fingerprint: ssh.FingerprintSHA256(pk),
	}
	if cp, ok := pk.(ssh.CryptoPublicKey); ok {
		k.Bits = bitsOf(cp)
	}
	priv := strings.TrimSuffix(pubPath, ".pub")
	if _, err := os.Stat(priv); err == nil {
		k.PrivatePath = priv
	}
	return k, nil
}

// GenerateOptions configures key generation.
type GenerateOptions struct {
	Path       string // private key path; .pub is added for the public key
	Type       string // ed25519 (default), rsa, ecdsa
	Comment    string
	Passphrase *string // nil = let ssh-keygen prompt interactively
}

// GenerateCmd builds the ssh-keygen command for opts. The caller decides how
// to run it (attached to the terminal, or from the TUI).
func GenerateCmd(opts GenerateOptions) (*exec.Cmd, error) {
	if opts.Path == "" {
		return nil, errors.New("key path is required")
	}
	if _, err := os.Stat(opts.Path); err == nil {
		return nil, fmt.Errorf("%s already exists", opts.Path)
	}
	if err := os.MkdirAll(filepath.Dir(opts.Path), 0o700); err != nil {
		return nil, err
	}
	bin, err := exec.LookPath("ssh-keygen")
	if err != nil {
		return nil, errors.New("ssh-keygen not found: install the OpenSSH client (Settings > Apps > Optional features)")
	}
	typ := opts.Type
	if typ == "" {
		typ = "ed25519"
	}
	args := []string{"-t", typ, "-f", opts.Path}
	if typ == "rsa" {
		args = append(args, "-b", "4096")
	}
	if opts.Comment != "" {
		args = append(args, "-C", opts.Comment)
	}
	if opts.Passphrase != nil {
		args = append(args, "-N", *opts.Passphrase)
	}
	return exec.Command(bin, args...), nil
}

// remoteInstall appends the key read from stdin to ~/.ssh/authorized_keys on
// a POSIX server, skipping it if already present (the equivalent of
// ssh-copy-id, which Windows does not ship).
const remoteInstall = `umask 077; mkdir -p ~/.ssh && k=$(cat) && touch ~/.ssh/authorized_keys && ` +
	`(grep -qxF "$k" ~/.ssh/authorized_keys || echo "$k" >> ~/.ssh/authorized_keys) && echo "sshm: key installed"`

// CopyIDCmd builds an ssh command that installs pubPath on the server.
// sshArgs are the ssh arguments that select the server (e.g. ["-F", cfg, "web1"]).
func CopyIDCmd(sshBin string, sshArgs []string, pubPath string) (*exec.Cmd, error) {
	data, err := os.ReadFile(pubPath)
	if err != nil {
		return nil, err
	}
	if _, _, _, _, err := ssh.ParseAuthorizedKey(data); err != nil {
		return nil, fmt.Errorf("%s is not a valid public key: %w", pubPath, err)
	}
	cmd := exec.Command(sshBin, append(append([]string{}, sshArgs...), remoteInstall)...)
	cmd.Stdin = bytes.NewReader(append(bytes.TrimSpace(data), '\n'))
	return cmd, nil
}
