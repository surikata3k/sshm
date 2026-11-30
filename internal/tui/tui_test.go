package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func keyRunes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func send(m *model, msgs ...tea.Msg) {
	for _, msg := range msgs {
		m.Update(msg)
	}
}

func typeText(m *model, s string) {
	for _, r := range s {
		send(m, keyRunes(string(r)))
	}
}

func TestAddEditFavDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	os.WriteFile(path, []byte("Host old\n    HostName 1.1.1.1\n"), 0o600)
	m, err := newModel(path, "")
	if err != nil {
		t.Fatal(err)
	}
	send(m, tea.WindowSizeMsg{Width: 100, Height: 30})

	// Add a host through the form.
	send(m, keyRunes("a"))
	if m.mode != modeForm {
		t.Fatalf("mode = %v, want form", m.mode)
	}
	typeText(m, "new")
	send(m, tea.KeyMsg{Type: tea.KeyTab})
	typeText(m, "10.0.0.9")
	send(m, tea.KeyMsg{Type: tea.KeyTab})
	typeText(m, "admin")
	send(m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.mode != modeList || m.statusIsError {
		t.Fatalf("form not saved: mode=%v status=%q", m.mode, m.status)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "Host new\n    HostName 10.0.0.9\n    User admin\n") {
		t.Fatalf("config after add:\n%s", data)
	}

	// Toggle favourite on the selected (new) host.
	if h, _ := m.selected(); h.Alias != "new" {
		t.Fatalf("selected %q, want new", h.Alias)
	}
	send(m, keyRunes("f"))
	data, _ = os.ReadFile(path)
	if !strings.Contains(string(data), "#sshm fav") {
		t.Fatalf("favourite not saved:\n%s", data)
	}

	// Delete with confirmation.
	send(m, keyRunes("d"))
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v, want confirm", m.mode)
	}
	send(m, keyRunes("y"))
	data, _ = os.ReadFile(path)
	if strings.Contains(string(data), "Host new") {
		t.Fatalf("host not deleted:\n%s", data)
	}
	if !strings.Contains(m.View(), "old") {
		t.Error("remaining host not shown in view")
	}
}

func TestFormValidation(t *testing.T) {
	m, err := newModel(filepath.Join(t.TempDir(), "config"), "")
	if err != nil {
		t.Fatal(err)
	}
	send(m, keyRunes("a"))
	typeText(m, "bad alias")
	send(m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.mode != modeForm || m.form.err == "" {
		t.Fatal("invalid alias accepted")
	}
}
