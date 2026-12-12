// Package model contains the checklist shared by all three runtimes.
package model

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var choices = [...]string{
	"Plant carrots 🥕",
	"Go to the market 🛒",
	"Read a book 📚",
	"See friends 👋",
}

var (
	title = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	done  = lipgloss.NewStyle().Foreground(lipgloss.Color("79"))
	hint  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

// Model starts with an empty checklist. Each session owns its selections.
type Model struct {
	cursor        int
	checked       [len(choices)]bool
	width, height int
	quitting      bool
}

func (m Model) Init() tea.Cmd { return nil }

// The heading and a blank line precede the first clickable row.
const firstRow = 2

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tea.MouseClickMsg:
		i := msg.Y - firstRow
		if msg.Button == tea.MouseLeft && i >= 0 && i < len(choices) {
			m.cursor = i
			m.checked[i] = !m.checked[i]
		}

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(len(choices)-1, m.cursor+1)
		case "enter", "space":
			m.checked[m.cursor] = !m.checked[m.cursor]
		case "r":
			m.checked = [len(choices)]bool{}
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("Bye! 👋\n")
	}

	lines := []string{title.Render("  What to do today?"), ""}
	count := 0
	for i, choice := range choices {
		cursor := "  "
		if m.cursor == i {
			cursor = "▸ "
		}
		item := "○ " + choice
		if m.checked[i] {
			item = done.Render("● " + choice)
			count++
		}
		lines = append(lines, "  "+cursor+item)
	}

	progress := fmt.Sprintf("  %d/%d done", count, len(choices))
	if count == len(choices) {
		progress = "  All done!"
	}
	lines = append(lines, "", done.Render(progress),
		hint.Render("  ↑/↓ or j/k to move"),
		hint.Render("  Enter, Space or tap to toggle"),
		hint.Render("  r to reset • q to quit"))
	if m.width > 0 {
		lines = append(lines, hint.Render(fmt.Sprintf("  %d × %d", m.width, m.height)))
	}

	// Clip long lines so each clickable item stays on its own row.
	screen := lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height)
	v := tea.NewView(screen.Render(strings.Join(lines, "\n")))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}
