package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	repoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	labelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("63")).Border(lipgloss.RoundedBorder()).Padding(0, 1)
	metadataStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)
