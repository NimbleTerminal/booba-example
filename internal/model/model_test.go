package model

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func update(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestKeyboard(t *testing.T) {
	var m Model
	for range len(choices) {
		m = update(m, tea.KeyPressMsg{Code: tea.KeyDown})
	}
	m = update(m, tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !m.checked[len(choices)-1] {
		t.Fatal("expected Space to select the last item")
	}
	m = update(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.checked[m.cursor] {
		t.Fatal("expected Enter to deselect the item")
	}
	for range len(choices) {
		m = update(m, tea.KeyPressMsg{Code: 'k'})
	}
	if m.cursor != 0 {
		t.Fatal("cursor should stop at the first item")
	}
	next, quit := m.Update(tea.KeyPressMsg{Code: 'q'})
	if v := next.View(); v.AltScreen || v.Content != "Bye! 👋\n" {
		t.Fatalf("expected farewell outside the alternate screen, got %#v", v)
	}
	if quit == nil {
		t.Fatal("missing quit command")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatal("expected tea.QuitMsg")
	}
}

func TestChecklist(t *testing.T) {
	var m Model
	for i := range choices {
		m = update(m, tea.MouseClickMsg{Button: tea.MouseLeft, Y: firstRow + i})
		if m.cursor != i || !m.checked[i] {
			t.Fatalf("click did not select item %d", i)
		}
	}
	if !strings.Contains(m.View().Content, "All done!") {
		t.Fatal("missing completion message")
	}
	m = update(m, tea.KeyPressMsg{Code: 'r'})
	if m.checked != (Model{}).checked {
		t.Fatal("reset left items checked")
	}
	for _, y := range []int{firstRow - 1, firstRow + len(choices)} {
		if update(m, tea.MouseClickMsg{Button: tea.MouseLeft, Y: y}) != m {
			t.Fatal("click outside list changed the model")
		}
	}
}

func TestResize(t *testing.T) {
	m := update(Model{}, tea.WindowSizeMsg{Width: 16, Height: 7})
	v := m.View()
	if !v.AltScreen || v.MouseMode == tea.MouseModeNone {
		t.Fatal("expected alternate screen and mouse tracking")
	}
	if lipgloss.Width(v.Content) > m.width || lipgloss.Height(v.Content) > m.height {
		t.Fatalf("view exceeds terminal size: %q", v.Content)
	}
	lines := strings.Split(v.Content, "\n")
	if !strings.Contains(lines[firstRow+1], "Go to") {
		t.Fatal("narrow view moved the second item off its clickable row")
	}
}
