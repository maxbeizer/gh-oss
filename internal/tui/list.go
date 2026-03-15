package tui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/maxbeizer/gh-oss/internal/config"
	"github.com/maxbeizer/gh-oss/internal/search"
)

type issueItem struct {
	issue search.Issue
}

func (i issueItem) Title() string { return i.issue.Title }
func (i issueItem) Description() string {
	var parts []string
	if i.issue.RepoFullName != "" {
		parts = append(parts, i.issue.RepoFullName)
	}
	if i.issue.RepoStars > 0 {
		parts = append(parts, fmt.Sprintf("⭐ %d", i.issue.RepoStars))
	}
	if !i.issue.UpdatedAt.IsZero() {
		parts = append(parts, fmt.Sprintf("🔄 %s", i.issue.UpdatedAt.Format("Jan 2, 2006")))
	} else if !i.issue.CreatedAt.IsZero() {
		parts = append(parts, i.issue.CreatedAt.Format("Jan 2, 2006"))
	}
	if i.issue.Comments > 0 {
		parts = append(parts, fmt.Sprintf("💬 %d", i.issue.Comments))
	}
	if i.issue.Language != "" {
		parts = append(parts, i.issue.Language)
	}
	if len(i.issue.Labels) > 0 {
		parts = append(parts, labelStyle.Render("["+strings.Join(i.issue.Labels, ", ")+"]"))
	}
	return strings.Join(parts, " • ")
}
func (i issueItem) FilterValue() string { return i.issue.Title }

var (
	keySave    = key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "save"))
	keyDelete  = key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "remove"))
	keyQuit    = key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit"))
	keyEnter   = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "details"))
	keyOpen    = key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open in browser"))
	keyBack    = key.NewBinding(key.WithKeys("esc", "backspace"), key.WithHelp("esc", "back"))
)

// view tracks which screen is active.
type view int

const (
	listView view = iota
	detailView
)

type saveResultMsg struct{ err error }
type removeResultMsg struct{ err error }

type model struct {
	list     list.Model
	viewport viewport.Model
	current  view
	selected search.Issue
	save     func(search.Issue) error
	remove   func(string) error
	width    int
	height   int
	status   string
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height)
		if m.current == detailView {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - 2
		}
		return m, nil
	case saveResultMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Error: %s", msg.err)
		} else {
			m.status = "✓ Saved!"
		}
		return m, nil
	case removeResultMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("Error: %s", msg.err)
		} else {
			m.status = "✓ Removed!"
			// Remove the item from the list.
			idx := m.list.Index()
			items := m.list.Items()
			if idx >= 0 && idx < len(items) {
				items = append(items[:idx], items[idx+1:]...)
				m.list.SetItems(items)
			}
		}
		return m, nil
	case tea.KeyMsg:
		m.status = ""
		if m.current == detailView {
			return m.updateDetail(msg)
		}
		return m.updateList(msg)
	}

	if m.current == detailView {
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keyQuit):
		return m, tea.Quit
	case key.Matches(msg, keyEnter):
		if item, ok := m.list.SelectedItem().(issueItem); ok {
			m.selected = item.issue
			m.current = detailView
			m.viewport = viewport.New(m.width, m.height-2)
			m.viewport.SetContent(renderDetail(item.issue, m.width))
			return m, nil
		}
	case key.Matches(msg, keyOpen):
		if item, ok := m.list.SelectedItem().(issueItem); ok {
			return m, openURL(item.issue.URL)
		}
	case key.Matches(msg, keySave):
		if m.save != nil {
			if item, ok := m.list.SelectedItem().(issueItem); ok {
				issue := item.issue
				return m, func() tea.Msg {
					return saveResultMsg{err: m.save(issue)}
				}
			}
		}
	case key.Matches(msg, keyDelete):
		if m.remove != nil {
			if item, ok := m.list.SelectedItem().(issueItem); ok {
				url := item.issue.URL
				return m, func() tea.Msg {
					return removeResultMsg{err: m.remove(url)}
				}
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keyBack):
		m.current = listView
		return m, nil
	case key.Matches(msg, keyQuit):
		return m, tea.Quit
	case key.Matches(msg, keyOpen):
		return m, openURL(m.selected.URL)
	case key.Matches(msg, keySave):
		if m.save != nil {
			issue := m.selected
			return m, func() tea.Msg {
				return saveResultMsg{err: m.save(issue)}
			}
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.current == detailView {
		status := ""
		if m.status != "" {
			status = " • " + m.status
		}
		help := metadataStyle.Render("esc back • o open in browser • s save • q quit" + status)
		return m.viewport.View() + "\n" + help
	}
	if m.status != "" {
		return m.list.View() + "\n" + metadataStyle.Render(m.status)
	}
	return m.list.View()
}

func renderDetail(issue search.Issue, width int) string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	urlStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Underline(true)

	var b strings.Builder
	b.WriteString(titleStyle.Render(issue.Title))
	b.WriteString("\n")
	b.WriteString(urlStyle.Render(issue.URL))
	b.WriteString("\n\n")

	var meta []string
	if issue.RepoFullName != "" {
		meta = append(meta, fmt.Sprintf("Repo:     %s", issue.RepoFullName))
	}
	if issue.RepoStars > 0 {
		meta = append(meta, fmt.Sprintf("Stars:    ⭐ %d", issue.RepoStars))
	}
	if issue.Language != "" {
		meta = append(meta, fmt.Sprintf("Language: %s", issue.Language))
	}
	if !issue.CreatedAt.IsZero() {
		meta = append(meta, fmt.Sprintf("Created:  %s", issue.CreatedAt.Format("Jan 2, 2006")))
	}
	if !issue.UpdatedAt.IsZero() {
		meta = append(meta, fmt.Sprintf("Updated:  %s", issue.UpdatedAt.Format("Jan 2, 2006")))
	}
	if issue.Comments > 0 {
		meta = append(meta, fmt.Sprintf("Comments: 💬 %d", issue.Comments))
	}
	if len(issue.Labels) > 0 {
		meta = append(meta, fmt.Sprintf("Labels:   %s", strings.Join(issue.Labels, ", ")))
	}
	b.WriteString(strings.Join(meta, "\n"))

	if issue.Body != "" {
		b.WriteString("\n\n")
		b.WriteString(headerStyle.Render("Description"))
		b.WriteString("\n")
		b.WriteString(strings.Repeat("─", min(width, 60)))
		b.WriteString("\n")
		// Trim excessive whitespace but preserve structure.
		body := strings.TrimSpace(issue.Body)
		b.WriteString(body)
	}

	b.WriteString("\n")
	return b.String()
}

func RunIssueList(title string, issues []search.Issue) error {
	items := make([]list.Item, 0, len(issues))
	for _, issue := range issues {
		items = append(items, issueItem{issue: issue})
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = title
	l.SetFilteringEnabled(true)
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{keySave, keyOpen}
	}
	m := model{
		list: l,
		save: func(issue search.Issue) error {
			return config.AddSaved(issue)
		},
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func RunSavedList(title string, saved []config.SavedIssue) error {
	items := make([]list.Item, 0, len(saved))
	for _, s := range saved {
		issue := search.Issue{
			Title:        s.Title,
			URL:          s.URL,
			RepoFullName: s.Repo,
			CreatedAt:    s.SavedAt,
		}
		items = append(items, issueItem{issue: issue})
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = title
	l.SetFilteringEnabled(true)
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{keyOpen, keyDelete}
	}
	m := model{
		list:   l,
		remove: config.RemoveSaved,
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func openURL(url string) tea.Cmd {
	return func() tea.Msg {
		var c *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			c = exec.Command("open", url)
		case "windows":
			c = exec.Command("cmd", "/c", "start", url)
		default:
			c = exec.Command("xdg-open", url)
		}
		if err := c.Start(); err != nil {
			return saveResultMsg{err: fmt.Errorf("opening browser: %w", err)}
		}
		return nil
	}
}
