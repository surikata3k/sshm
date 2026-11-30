package tui

import (
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/surikata3k/sshm/internal/keys"
	"github.com/surikata3k/sshm/internal/sshexec"
)

func (m *model) loadKeys() {
	dir, err := keys.Dir()
	if err != nil {
		m.setErr(err)
		return
	}
	ks, err := keys.List(dir)
	if err != nil {
		m.setErr(err)
	}
	m.keys = ks
	if m.keyIdx >= len(ks) {
		m.keyIdx = max(0, len(ks)-1)
	}
}

func (m *model) updateKeys(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	m.status = ""
	switch k.String() {
	case "esc", "q", "K":
		m.mode = modeList
	case "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		if m.keyIdx > 0 {
			m.keyIdx--
		}
	case "down", "j":
		if m.keyIdx < len(m.keys)-1 {
			m.keyIdx++
		}
	case "g":
		// ssh-keygen asks interactively for the file name and passphrase.
		bin, err := exec.LookPath("ssh-keygen")
		if err != nil {
			m.setErr(fmt.Errorf("ssh-keygen not found: install the OpenSSH client"))
			return m, nil
		}
		return m, tea.ExecProcess(exec.Command(bin, "-t", "ed25519"), func(err error) tea.Msg {
			return execDoneMsg{what: "ssh-keygen", err: err}
		})
	case "c", "enter":
		if len(m.keys) == 0 {
			return m, nil
		}
		key := m.keys[m.keyIdx]
		def := ""
		if h, ok := m.selected(); ok {
			def = h.Alias
		}
		return m, m.ask("Install "+key.Name+".pub on host:", def, func(host string) tea.Cmd {
			bin, err := sshexec.Binary()
			if err != nil {
				m.setErr(err)
				return nil
			}
			var args []string
			if m.sshF != "" {
				args = append(args, "-F", m.sshF)
			}
			c, err := keys.CopyIDCmd(bin, append(args, host), key.PublicPath)
			if err != nil {
				m.setErr(err)
				return nil
			}
			return tea.ExecProcess(c, func(err error) tea.Msg {
				return execDoneMsg{what: "install key on " + host, err: err}
			})
		})
	}
	return m, nil
}

func (m *model) keysView() string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("SSH keys") + "\n\n")
	if len(m.keys) == 0 {
		sb.WriteString(dimStyle.Render("No keys found in ~/.ssh. Press g to generate one.") + "\n")
	}
	for i, k := range m.keys {
		cursor, name := "  ", fmt.Sprintf("%-22s", k.Name)
		if i == m.keyIdx {
			cursor, name = selectStyle.Render("> "), selectStyle.Render(name)
		}
		rest := fmt.Sprintf(" %-20s %s  %s", k.Type, k.Fingerprint, dimStyle.Render(k.Comment))
		if k.PrivatePath == "" {
			rest += dimStyle.Render(" (public only)")
		}
		sb.WriteString(cursor + name + rest + "\n")
	}
	sb.WriteString("\n" + dimStyle.Render("↑↓ select · c/enter install on a server · g generate new key · esc back"))
	return sb.String()
}
