package sshconfig

import (
	"strings"
)

// HostInfo is a flattened, read-only view of a Host block.
type HostInfo struct {
	Alias         string   `json:"alias"`
	Patterns      []string `json:"patterns"`
	HostName      string   `json:"hostname,omitempty"`
	User          string   `json:"user,omitempty"`
	Port          string   `json:"port,omitempty"`
	IdentityFiles []string `json:"identityFiles,omitempty"`
	ProxyJump     string   `json:"proxyJump,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	Favorite      bool     `json:"favorite,omitempty"`
	Options       []Option `json:"options"`
}

// Info returns the HostInfo of a block.
func (b *Block) Info() HostInfo {
	m := b.Meta()
	return HostInfo{
		Alias:         b.Alias(),
		Patterns:      b.Patterns(),
		HostName:      b.Get("HostName"),
		User:          b.Get("User"),
		Port:          b.Get("Port"),
		IdentityFiles: b.GetAll("IdentityFile"),
		ProxyJump:     b.Get("ProxyJump"),
		Tags:          m.Tags,
		Favorite:      m.Favorite,
		Options:       b.Options(),
	}
}

// Target returns a short "user@host:port" description.
func (h HostInfo) Target() string {
	t := h.HostName
	if t == "" {
		t = h.Alias
	}
	if h.User != "" {
		t = h.User + "@" + t
	}
	if h.Port != "" && h.Port != "22" {
		t += ":" + h.Port
	}
	return t
}

// Matches reports whether the host matches a free-text filter (alias,
// hostname, user or tag, case-insensitive).
func (h HostInfo) Matches(q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}
	fields := append([]string{h.HostName, h.User}, h.Patterns...)
	fields = append(fields, h.Tags...)
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}
