package sshconfig

import (
	"sort"
	"strings"
)

// sshm stores its own metadata (tags, favourite flag) in a comment line inside
// the host block, e.g.
//
//	Host web1
//	    #sshm tags=prod,web fav
//	    HostName 10.0.0.10
//
// ssh ignores comments, so the file stays fully compatible with OpenSSH.
const metaPrefix = "#sshm"

func isMeta(l *Line) bool {
	return l.Comment && strings.HasPrefix(strings.TrimLeft(l.raw, " \t"), metaPrefix)
}

// Meta is the sshm-specific metadata of a host.
type Meta struct {
	Tags     []string
	Favorite bool
}

// Meta returns the metadata stored in the block.
func (b *Block) Meta() Meta {
	var m Meta
	for _, l := range b.Lines {
		if !isMeta(l) {
			continue
		}
		body := strings.TrimPrefix(strings.TrimLeft(l.raw, " \t"), metaPrefix)
		for _, f := range strings.Fields(body) {
			switch {
			case f == "fav":
				m.Favorite = true
			case strings.HasPrefix(f, "tags="):
				for _, t := range strings.Split(strings.TrimPrefix(f, "tags="), ",") {
					if t = strings.TrimSpace(t); t != "" {
						m.Tags = append(m.Tags, t)
					}
				}
			}
		}
	}
	return m
}

// SetMeta replaces the metadata of the block. Empty metadata removes the line.
func (b *Block) SetMeta(m Meta) {
	tags := normTags(m.Tags)
	var parts []string
	if len(tags) > 0 {
		parts = append(parts, "tags="+strings.Join(tags, ","))
	}
	if m.Favorite {
		parts = append(parts, "fav")
	}

	kept := b.Lines[:0]
	for _, l := range b.Lines {
		if !isMeta(l) {
			kept = append(kept, l)
		}
	}
	b.Lines = kept
	if len(parts) == 0 {
		return
	}
	nl := &Line{indent: b.indent(), Comment: true, raw: metaPrefix + " " + strings.Join(parts, " "), dirty: true}
	// Metadata goes first in the block, right after the Host line.
	b.Lines = append([]*Line{nl}, b.Lines...)
}

func normTags(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		t = strings.ReplaceAll(t, " ", "-")
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

// HasTag reports whether the host has the given tag.
func (m Meta) HasTag(tag string) bool {
	tag = strings.ToLower(tag)
	for _, t := range m.Tags {
		if t == tag {
			return true
		}
	}
	return false
}
