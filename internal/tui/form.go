package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/surikata3k/sshm/internal/sshconfig"
)

type field struct {
	label, key, placeholder string
}

// Fields edited by the form. key is the ssh option ("" for alias and tags).
var fields = []field{
	{"Alias", "", "web1"},
	{"HostName", "HostName", "192.168.1.10 or web1.example.com"},
	{"User", "User", "admin"},
	{"Port", "Port", "22"},
	{"IdentityFile", "IdentityFile", "~/.ssh/id_ed25519"},
	{"ProxyJump", "ProxyJump", "bastion"},
	{"Tags", "", "prod, web"},
}

const (
	fAlias = 0
	fTags  = 6 // last entry of fields
)

type form struct {
	orig   string // alias being edited; "" when adding
	inputs []textinput.Model
	focus  int
	err    string
}

func newForm(h *sshconfig.HostInfo) *form {
	f := &form{}
	for _, fd := range fields {
		ti := textinput.New()
		ti.Placeholder = fd.placeholder
		ti.CharLimit = 512
		ti.Width = 50
		f.inputs = append(f.inputs, ti)
	}
	if h != nil {
		f.orig = h.Alias
		f.inputs[fAlias].SetValue(h.Alias)
		f.inputs[1].SetValue(h.HostName)
		f.inputs[2].SetValue(h.User)
		f.inputs[3].SetValue(h.Port)
		if len(h.IdentityFiles) > 0 {
			f.inputs[4].SetValue(h.IdentityFiles[0])
		}
		f.inputs[5].SetValue(h.ProxyJump)
		f.inputs[fTags].SetValue(strings.Join(h.Tags, ", "))
	}
	f.inputs[0].Focus()
	return f
}

func (f *form) setFocus(i int) {
	f.inputs[f.focus].Blur()
	f.focus = (i + len(f.inputs)) % len(f.inputs)
	f.inputs[f.focus].Focus()
}

func (f *form) value(i int) string { return strings.TrimSpace(f.inputs[i].Value()) }

func (m *model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	f := m.form
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			m.mode = modeList
			m.setOK("Cancelled")
			return m, nil
		case "tab", "down":
			f.setFocus(f.focus + 1)
			return m, nil
		case "shift+tab", "up":
			f.setFocus(f.focus - 1)
			return m, nil
		case "enter":
			if f.focus < len(f.inputs)-1 {
				f.setFocus(f.focus + 1)
				return m, nil
			}
			return m, m.submitForm()
		case "ctrl+s":
			return m, m.submitForm()
		}
	}
	var cmd tea.Cmd
	f.inputs[f.focus], cmd = f.inputs[f.focus].Update(msg)
	return m, cmd
}

func (m *model) submitForm() tea.Cmd {
	f := m.form
	alias := f.value(fAlias)
	if err := sshconfig.ValidAlias(alias); err != nil {
		f.err = err.Error()
		return nil
	}
	if p := f.value(3); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			f.err = fmt.Sprintf("invalid port %q", p)
			return nil
		}
	}
	if err := m.applyForm(alias); err != nil {
		f.err = err.Error()
		_ = m.reload() // discard partial in-memory changes
		return nil
	}
	verb := "Updated"
	if f.orig == "" {
		verb = "Added"
	}
	m.mode = modeList
	m.commit(fmt.Sprintf("%s %q", verb, alias))
	m.selectAlias(alias)
	return nil
}

func (m *model) applyForm(alias string) error {
	f := m.form
	var b *sshconfig.Block
	var err error
	if f.orig == "" {
		b, err = m.cfg.Add(alias)
	} else {
		if err = m.cfg.Rename(f.orig, alias); err == nil {
			b, err = m.cfg.Find(alias)
		}
	}
	if err != nil {
		return err
	}
	for i, fd := range fields {
		if fd.key == "" {
			continue
		}
		if fd.key == "IdentityFile" {
			// Only touch IdentityFile if the first one changed, so extra
			// IdentityFile lines written by hand are preserved.
			if cur := b.GetAll("IdentityFile"); len(cur) > 0 && cur[0] == f.value(i) {
				continue
			}
		}
		b.Set(fd.key, f.value(i))
	}
	meta := b.Meta()
	meta.Tags = strings.Split(f.value(fTags), ",")
	b.SetMeta(meta)
	return nil
}

func (f *form) view() string {
	title := "Add host"
	if f.orig != "" {
		title = "Edit host " + f.orig
	}
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(title) + "\n\n")
	for i, fd := range fields {
		sb.WriteString(labelStyle.Render(fd.label) + f.inputs[i].View() + "\n")
	}
	sb.WriteString("\n")
	if f.err != "" {
		sb.WriteString(errStyle.Render("✗ "+f.err) + "\n")
	}
	sb.WriteString(dimStyle.Render("tab/↑↓ move · enter next/save · ctrl+s save · esc cancel · empty field = remove option"))
	return sb.String()
}
