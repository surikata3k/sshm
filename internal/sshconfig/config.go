// Package sshconfig reads and writes OpenSSH client configuration files
// while preserving comments, blank lines, indentation and ordering.
//
// Only lines that are explicitly modified are re-rendered; everything else is
// written back byte-for-byte, so editing one host never reformats the rest of
// the file.
package sshconfig

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Line is a single physical line of the config file.
type Line struct {
	raw     string // original text (without line ending); used when !dirty
	indent  string
	Key     string // option keyword as written (e.g. "HostName"); empty for blank/comment lines
	Value   string // option value (unquoted as written)
	Comment bool   // true for lines starting with '#'
	dirty   bool
}

// Blank reports whether the line is empty or whitespace only.
func (l *Line) Blank() bool { return l.Key == "" && !l.Comment }

func (l *Line) render() string {
	if !l.dirty {
		return l.raw
	}
	switch {
	case l.Comment:
		return l.indent + l.raw
	case l.Key == "":
		return ""
	case l.Value == "":
		return l.indent + l.Key
	}
	return l.indent + l.Key + " " + l.Value
}

// Block is a "Host" or "Match" section and the lines that follow it.
type Block struct {
	header *Line
	Lines  []*Line
}

// Kind returns "Host" or "Match".
func (b *Block) Kind() string {
	if strings.EqualFold(b.header.Key, "match") {
		return "Match"
	}
	return "Host"
}

// Patterns returns the patterns of the Host line (e.g. ["web1", "web1.example.com"]).
func (b *Block) Patterns() []string { return strings.Fields(b.header.Value) }

// Alias returns the first pattern of the Host line.
func (b *Block) Alias() string {
	p := b.Patterns()
	if len(p) == 0 {
		return ""
	}
	return p[0]
}

// IsWildcard reports whether every pattern of the block contains a wildcard
// or negation, i.e. the block cannot be connected to directly.
func (b *Block) IsWildcard() bool {
	if b.Kind() != "Host" {
		return true
	}
	for _, p := range b.Patterns() {
		if !strings.ContainsAny(p, "*?!") {
			return false
		}
	}
	return true
}

// Get returns the value of the first option named key (case-insensitive).
func (b *Block) Get(key string) string {
	for _, l := range b.Lines {
		if strings.EqualFold(l.Key, key) {
			return l.Value
		}
	}
	return ""
}

// GetAll returns all values of the option named key (e.g. multiple IdentityFile).
func (b *Block) GetAll(key string) []string {
	var out []string
	for _, l := range b.Lines {
		if strings.EqualFold(l.Key, key) {
			out = append(out, l.Value)
		}
	}
	return out
}

// Options returns the options of the block in file order.
func (b *Block) Options() []Option {
	var out []Option
	for _, l := range b.Lines {
		if l.Key != "" {
			out = append(out, Option{Key: l.Key, Value: l.Value})
		}
	}
	return out
}

// Option is a keyword/value pair.
type Option struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Set sets option key to value. The first existing occurrence is updated in
// place (keeping its indentation); further occurrences are removed. An empty
// value removes the option entirely.
func (b *Block) Set(key, value string) {
	if value == "" {
		b.Unset(key)
		return
	}
	found := false
	kept := b.Lines[:0]
	for _, l := range b.Lines {
		if strings.EqualFold(l.Key, key) {
			if found {
				continue
			}
			found = true
			if l.Value != value {
				l.Value = value
				l.dirty = true
			}
		}
		kept = append(kept, l)
	}
	b.Lines = kept
	if !found {
		b.insert(&Line{indent: b.indent(), Key: canonicalKey(key), Value: value, dirty: true})
	}
}

// Unset removes every occurrence of option key.
func (b *Block) Unset(key string) {
	kept := b.Lines[:0]
	for _, l := range b.Lines {
		if !strings.EqualFold(l.Key, key) {
			kept = append(kept, l)
		}
	}
	b.Lines = kept
}

// insert places a new line after the last option or metadata line of the
// block, so trailing blank lines and comments that visually belong to the
// next block stay where they are.
func (b *Block) insert(nl *Line) {
	pos := 0
	for i, l := range b.Lines {
		if l.Key != "" || isMeta(l) {
			pos = i + 1
		}
	}
	b.Lines = append(b.Lines, nil)
	copy(b.Lines[pos+1:], b.Lines[pos:])
	b.Lines[pos] = nl
}

func (b *Block) indent() string {
	for _, l := range b.Lines {
		if l.Key != "" {
			return l.indent
		}
	}
	return "    "
}

// Config is a parsed ssh_config file.
type Config struct {
	Preamble []*Line // lines before the first Host/Match
	Blocks   []*Block
	CRLF     bool // file used Windows line endings
}

// ErrNotFound is returned when a host alias does not exist.
var ErrNotFound = errors.New("host not found")

// Parse parses the contents of an ssh_config file.
func Parse(data string) *Config {
	c := &Config{CRLF: strings.Contains(data, "\r\n")}
	data = strings.ReplaceAll(data, "\r\n", "\n")
	data = strings.TrimSuffix(data, "\n")
	if data == "" {
		return c
	}
	var cur *Block
	for _, raw := range strings.Split(data, "\n") {
		l := parseLine(raw)
		if strings.EqualFold(l.Key, "host") || strings.EqualFold(l.Key, "match") {
			cur = &Block{header: l}
			c.Blocks = append(c.Blocks, cur)
			continue
		}
		if cur == nil {
			c.Preamble = append(c.Preamble, l)
		} else {
			cur.Lines = append(cur.Lines, l)
		}
	}
	return c
}

func parseLine(raw string) *Line {
	trimmed := strings.TrimLeft(raw, " \t")
	l := &Line{raw: raw, indent: raw[:len(raw)-len(trimmed)]}
	trimmed = strings.TrimRight(trimmed, " \t")
	switch {
	case trimmed == "":
		return l
	case strings.HasPrefix(trimmed, "#"):
		l.Comment = true
		return l
	}
	// Keyword and value are separated by whitespace and/or a single '='.
	i := strings.IndexAny(trimmed, " \t=")
	if i < 0 {
		l.Key = trimmed
		return l
	}
	l.Key = trimmed[:i]
	rest := strings.TrimLeft(trimmed[i:], " \t")
	rest = strings.TrimPrefix(rest, "=")
	l.Value = strings.TrimLeft(rest, " \t")
	return l
}

// String renders the config back to text.
func (c *Config) String() string {
	var sb strings.Builder
	nl := "\n"
	if c.CRLF {
		nl = "\r\n"
	}
	write := func(l *Line) { sb.WriteString(l.render()); sb.WriteString(nl) }
	for _, l := range c.Preamble {
		write(l)
	}
	for _, b := range c.Blocks {
		write(b.header)
		for _, l := range b.Lines {
			write(l)
		}
	}
	return sb.String()
}

// Hosts returns the Host blocks that can be connected to (no wildcards).
func (c *Config) Hosts() []*Block {
	var out []*Block
	for _, b := range c.Blocks {
		if !b.IsWildcard() {
			out = append(out, b)
		}
	}
	return out
}

// Find returns the Host block whose patterns include alias (exact match).
func (c *Config) Find(alias string) (*Block, error) {
	for _, b := range c.Blocks {
		if b.Kind() != "Host" {
			continue
		}
		for _, p := range b.Patterns() {
			if p == alias {
				return b, nil
			}
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrNotFound, alias)
}

// Add appends a new Host block. It fails if alias already exists or is not a
// valid alias.
func (c *Config) Add(alias string) (*Block, error) {
	if err := ValidAlias(alias); err != nil {
		return nil, err
	}
	if _, err := c.Find(alias); err == nil {
		return nil, fmt.Errorf("host %q already exists", alias)
	}
	// Keep a blank line between the previous content and the new block.
	if last := c.lastLine(); last != nil && !last.Blank() {
		c.appendLine(&Line{dirty: true})
	}
	b := &Block{header: &Line{Key: "Host", Value: alias, dirty: true}}
	// New hosts go before a trailing "Host *" block so its defaults still apply
	// to them (ssh uses the first value found for each option).
	idx := len(c.Blocks)
	if n := len(c.Blocks); n > 0 && c.Blocks[n-1].Kind() == "Host" && c.Blocks[n-1].Alias() == "*" {
		idx = n - 1
		b.Lines = append(b.Lines, &Line{dirty: true})
	}
	c.Blocks = append(c.Blocks, nil)
	copy(c.Blocks[idx+1:], c.Blocks[idx:])
	c.Blocks[idx] = b
	return b, nil
}

// Remove deletes the Host block identified by alias.
func (c *Config) Remove(alias string) error {
	b, err := c.Find(alias)
	if err != nil {
		return err
	}
	for i, x := range c.Blocks {
		if x == b {
			c.Blocks = append(c.Blocks[:i], c.Blocks[i+1:]...)
			break
		}
	}
	return nil
}

// Rename changes the first pattern of a Host block.
func (c *Config) Rename(alias, newAlias string) error {
	if alias == newAlias {
		return nil
	}
	if err := ValidAlias(newAlias); err != nil {
		return err
	}
	if _, err := c.Find(newAlias); err == nil {
		return fmt.Errorf("host %q already exists", newAlias)
	}
	b, err := c.Find(alias)
	if err != nil {
		return err
	}
	p := b.Patterns()
	for i := range p {
		if p[i] == alias {
			p[i] = newAlias
		}
	}
	b.header.Value = strings.Join(p, " ")
	b.header.dirty = true
	return nil
}

// Duplicate copies the options and metadata of alias into a new host newAlias.
func (c *Config) Duplicate(alias, newAlias string) (*Block, error) {
	src, err := c.Find(alias)
	if err != nil {
		return nil, err
	}
	dst, err := c.Add(newAlias)
	if err != nil {
		return nil, err
	}
	ind := src.indent()
	for _, l := range src.Lines {
		if l.Key != "" || isMeta(l) {
			cp := *l
			cp.indent = ind
			if cp.Comment {
				cp.raw = strings.TrimLeft(cp.raw, " \t")
			}
			cp.dirty = true
			dst.insert(&cp)
		}
	}
	return dst, nil
}

func (c *Config) lastLine() *Line {
	if n := len(c.Blocks); n > 0 {
		b := c.Blocks[n-1]
		if m := len(b.Lines); m > 0 {
			return b.Lines[m-1]
		}
		return b.header
	}
	if n := len(c.Preamble); n > 0 {
		return c.Preamble[n-1]
	}
	return nil
}

func (c *Config) appendLine(l *Line) {
	if n := len(c.Blocks); n > 0 {
		c.Blocks[n-1].Lines = append(c.Blocks[n-1].Lines, l)
		return
	}
	c.Preamble = append(c.Preamble, l)
}

// ValidAlias checks that alias can be used as a connectable Host name.
func ValidAlias(alias string) error {
	switch {
	case alias == "":
		return errors.New("alias cannot be empty")
	case strings.ContainsAny(alias, " \t\"'#"):
		return fmt.Errorf("alias %q cannot contain spaces, quotes or '#'", alias)
	case strings.ContainsAny(alias, "*?!"):
		return fmt.Errorf("alias %q cannot contain wildcards", alias)
	}
	return nil
}

var knownKeys = func() map[string]string {
	keys := []string{
		"HostName", "User", "Port", "IdentityFile", "IdentitiesOnly", "ProxyJump",
		"ProxyCommand", "LocalForward", "RemoteForward", "DynamicForward",
		"ForwardAgent", "ServerAliveInterval", "ServerAliveCountMax",
		"StrictHostKeyChecking", "UserKnownHostsFile", "Compression",
		"AddKeysToAgent", "RequestTTY", "RemoteCommand", "SetEnv", "SendEnv",
		"ConnectTimeout", "LogLevel", "PreferredAuthentications", "Include",
	}
	m := make(map[string]string, len(keys))
	for _, k := range keys {
		m[strings.ToLower(k)] = k
	}
	return m
}()

func canonicalKey(k string) string {
	if c, ok := knownKeys[strings.ToLower(k)]; ok {
		return c
	}
	return k
}

// KnownKeys returns the option keywords sshm offers for completion.
func KnownKeys() []string {
	out := make([]string, 0, len(knownKeys))
	for _, v := range knownKeys {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
