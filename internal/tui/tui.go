// Package tui implements the interactive terminal interface of sshm.
package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/surikata3k/sshm/internal/keys"
	"github.com/surikata3k/sshm/internal/sshconfig"
	"github.com/surikata3k/sshm/internal/sshexec"
)

// Run starts the TUI. path is the config file to edit; sshF is the value to
// pass to ssh -F ("" for the default file).
func Run(path, sshF string) error {
	m, err := newModel(path, sshF)
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

type mode int

const (
	modeList mode = iota
	modeForm
	modeConfirm
	modePrompt
	modeKeys
)

var (
	appStyle    = lipgloss.NewStyle().Padding(1, 2)
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFDF5")).Background(lipgloss.Color("#3B6EA8")).Padding(0, 1)
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#E06C75"))
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#98C379"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E"))
	labelStyle  = lipgloss.NewStyle().Width(14).Foreground(lipgloss.Color("#61AFEF"))
	selectStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#E5C07B")).Bold(true)
)

type hostItem struct{ h sshconfig.HostInfo }

func (i hostItem) Title() string {
	if i.h.Favorite {
		return "★ " + i.h.Alias
	}
	return i.h.Alias
}

func (i hostItem) Description() string {
	d := i.h.Target()
	if len(i.h.Tags) > 0 {
		d += "  #" + strings.Join(i.h.Tags, " #")
	}
	return d
}

func (i hostItem) FilterValue() string {
	return strings.Join(append([]string{i.h.Alias, i.h.HostName, i.h.User}, i.h.Tags...), " ")
}

type keyMap struct {
	connect, add, edit, del, dup, fav, keys, quit key.Binding
}

var km = keyMap{
	connect: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "connect")),
	add:     key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
	edit:    key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	del:     key.NewBinding(key.WithKeys("d", "delete"), key.WithHelp("d", "delete")),
	dup:     key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "copy")),
	fav:     key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "favourite")),
	keys:    key.NewBinding(key.WithKeys("K"), key.WithHelp("K", "keys")),
	quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
}

type execDoneMsg struct {
	what string
	err  error
}

type model struct {
	path, sshF string
	cfg        *sshconfig.Config
	list       list.Model
	mode       mode
	form       *form

	prompt       textinput.Model
	promptLabel  string
	promptAction func(string) tea.Cmd
	promptBack   mode

	confirmText   string
	confirmAction func() tea.Cmd

	keys   []keys.Key
	keyIdx int

	status        string
	statusIsError bool
	width, height int
}

func newModel(path, sshF string) (*model, error) {
	m := &model{path: path, sshF: sshF}
	l := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	l.Title = "sshm · " + path
	l.Styles.Title = titleStyle
	l.SetStatusBarItemName("host", "hosts")
	l.AdditionalShortHelpKeys = func() []key.Binding { return []key.Binding{km.connect, km.add, km.edit, km.del} }
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{km.connect, km.add, km.edit, km.del, km.dup, km.fav, km.keys}
	}
	l.KeyMap.Quit = km.quit
	m.list = l
	if err := m.reload(); err != nil {
		return nil, err
	}
	return m, nil
}

// reload re-reads the config from disk (discarding unsaved in-memory changes).
func (m *model) reload() error {
	cfg, err := sshconfig.Load(m.path)
	if err != nil {
		return err
	}
	m.cfg = cfg
	var hosts []sshconfig.HostInfo
	for _, b := range cfg.Hosts() {
		hosts = append(hosts, b.Info())
	}
	sort.SliceStable(hosts, func(i, j int) bool { return hosts[i].Favorite && !hosts[j].Favorite })
	items := make([]list.Item, len(hosts))
	for i, h := range hosts {
		items[i] = hostItem{h}
	}
	m.list.SetItems(items)
	return nil
}

// commit saves the in-memory config; on failure it reloads from disk.
func (m *model) commit(okMsg string) {
	if err := sshconfig.Save(m.path, m.cfg); err != nil {
		m.setErr(err)
	} else {
		m.setOK(okMsg)
	}
	if err := m.reload(); err != nil {
		m.setErr(err)
	}
}

func (m *model) setOK(s string)   { m.status, m.statusIsError = s, false }
func (m *model) setErr(err error) { m.status, m.statusIsError = err.Error(), true }

func (m *model) selected() (sshconfig.HostInfo, bool) {
	it, ok := m.list.SelectedItem().(hostItem)
	return it.h, ok
}

func (m *model) selectAlias(alias string) {
	for i, it := range m.list.Items() {
		if it.(hostItem).h.Alias == alias {
			m.list.Select(i)
			return
		}
	}
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		h, v := appStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-1)
		return m, nil
	case execDoneMsg:
		if msg.err != nil {
			m.setErr(fmt.Errorf("%s: %w", msg.what, msg.err))
		} else {
			m.setOK(msg.what + " finished")
		}
		if err := m.reload(); err != nil {
			m.setErr(err)
		}
		m.loadKeys()
		return m, nil
	}

	switch m.mode {
	case modeForm:
		return m.updateForm(msg)
	case modeConfirm:
		return m.updateConfirm(msg)
	case modePrompt:
		return m.updatePrompt(msg)
	case modeKeys:
		return m.updateKeys(msg)
	}
	return m.updateList(msg)
}

func (m *model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok && m.list.FilterState() != list.Filtering {
		m.status = ""
		h, has := m.selected()
		switch {
		case key.Matches(k, km.connect) && has:
			return m, m.connect(h.Alias)
		case key.Matches(k, km.add):
			m.form = newForm(nil)
			m.mode = modeForm
			return m, textinput.Blink
		case key.Matches(k, km.edit) && has:
			m.form = newForm(&h)
			m.mode = modeForm
			return m, textinput.Blink
		case key.Matches(k, km.del) && has:
			m.confirm(fmt.Sprintf("Delete host %q? (y/n)", h.Alias), func() tea.Cmd {
				if err := m.cfg.Remove(h.Alias); err != nil {
					m.setErr(err)
					return nil
				}
				m.commit(fmt.Sprintf("Deleted %q (undo: sshm backup restore)", h.Alias))
				return nil
			})
			return m, nil
		case key.Matches(k, km.dup) && has:
			return m, m.ask("New alias for copy of "+h.Alias+":", h.Alias+"-copy", func(v string) tea.Cmd {
				if _, err := m.cfg.Duplicate(h.Alias, v); err != nil {
					m.setErr(err)
					_ = m.reload()
					return nil
				}
				m.commit(fmt.Sprintf("Copied %q to %q", h.Alias, v))
				m.selectAlias(v)
				return nil
			})
		case key.Matches(k, km.fav) && has:
			b, err := m.cfg.Find(h.Alias)
			if err != nil {
				m.setErr(err)
				return m, nil
			}
			meta := b.Meta()
			meta.Favorite = !meta.Favorite
			b.SetMeta(meta)
			m.commit("Updated favourites")
			m.selectAlias(h.Alias)
			return m, nil
		case key.Matches(k, km.keys):
			m.loadKeys()
			m.mode = modeKeys
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *model) connect(alias string) tea.Cmd {
	c, err := sshexec.Connect(m.sshF, alias)
	if err != nil {
		m.setErr(err)
		return nil
	}
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return execDoneMsg{what: "ssh " + alias, err: err}
	})
}

func (m *model) confirm(text string, action func() tea.Cmd) {
	m.confirmText, m.confirmAction = text, action
	m.mode = modeConfirm
}

func (m *model) updateConfirm(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch strings.ToLower(k.String()) {
	case "y":
		m.mode = modeList
		return m, m.confirmAction()
	case "n", "esc", "q":
		m.mode = modeList
		m.setOK("Cancelled")
	}
	return m, nil
}

func (m *model) ask(label, initial string, action func(string) tea.Cmd) tea.Cmd {
	ti := textinput.New()
	ti.SetValue(initial)
	ti.CursorEnd()
	ti.Focus()
	m.prompt, m.promptLabel, m.promptAction = ti, label, action
	m.promptBack = m.mode
	m.mode = modePrompt
	return textinput.Blink
}

func (m *model) updatePrompt(msg tea.Msg) (tea.Model, tea.Cmd) {
	back := m.promptBack
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			m.mode = back
			return m, nil
		case "enter":
			m.mode = back
			v := strings.TrimSpace(m.prompt.Value())
			if v == "" {
				return m, nil
			}
			return m, m.promptAction(v)
		}
	}
	var cmd tea.Cmd
	m.prompt, cmd = m.prompt.Update(msg)
	return m, cmd
}

func (m *model) View() string {
	var body string
	switch m.mode {
	case modeForm:
		body = m.form.view()
	case modeKeys:
		body = m.keysView()
	case modeConfirm:
		body = m.list.View() + "\n" + selectStyle.Render(m.confirmText)
		return appStyle.Render(body)
	case modePrompt:
		under := m.list.View()
		if m.promptBack == modeKeys {
			under = m.keysView()
		}
		body = under + "\n" + m.promptLabel + " " + m.prompt.View()
		return appStyle.Render(body)
	default:
		body = m.list.View()
	}
	return appStyle.Render(body + "\n" + m.statusLine())
}

func (m *model) statusLine() string {
	if m.status == "" {
		return ""
	}
	if m.statusIsError {
		return errStyle.Render("✗ " + m.status)
	}
	return okStyle.Render("✓ " + m.status)
}
