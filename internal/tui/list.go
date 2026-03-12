package tui

import (
	"fmt"
	"os/exec"
	"strings"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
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
	if !i.issue.CreatedAt.IsZero() {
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
	keySave  = key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "save"))
	keyQuit  = key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit"))
	keyEnter = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open"))
)

type listModel struct {
	list list.Model
	save func(search.Issue) error
}

func (m listModel) Init() tea.Cmd { return nil }

func (m listModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keyQuit):
			return m, tea.Quit
		case key.Matches(msg, keyEnter):
			if item, ok := m.list.SelectedItem().(issueItem); ok {
				return m, openURL(item.issue.URL)
			}
		case key.Matches(msg, keySave):
			if m.save != nil {
				if item, ok := m.list.SelectedItem().(issueItem); ok {
					_ = m.save(item.issue)
				}
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m listModel) View() string { return m.list.View() }

func RunIssueList(title string, issues []search.Issue) error {
	items := make([]list.Item, 0, len(issues))
	for _, issue := range issues {
		items = append(items, issueItem{issue: issue})
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = title
	l.SetFilteringEnabled(true)
	l.AdditionalShortHelpKeys = func() []key.Binding { return []key.Binding{keySave} }
	model := listModel{
		list: l,
		save: func(issue search.Issue) error {
			return config.AddSaved(issue)
		},
	}
	p := tea.NewProgram(model, tea.WithAltScreen())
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
	model := listModel{list: l}
	p := tea.NewProgram(model, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func openURL(url string) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("gh", "browse", url)
		_ = cmd.Start()
		return nil
	}
}
