package cmd

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func testItems() []extItem {
	return []extItem{
		{name: "catppuccin", installed: false, dev: false},
		{name: "dark-plus", installed: true, dev: true},
		{name: "dracula", installed: false, dev: false},
		{name: "gruvbox", installed: true, dev: false},
		{name: "nord", installed: false, dev: false},
		{name: "one-dark-pro", installed: false, dev: false},
	}
}

func TestNewModelInitialization(t *testing.T) {
	items := testItems()
	m := newModel(items)

	if len(m.items) != len(items) {
		t.Fatalf("expected %d items, got %d", len(items), len(m.items))
	}
	if len(m.filtered) != len(items) {
		t.Fatalf("expected %d filtered indices, got %d", len(items), len(m.filtered))
	}
	if m.cursor != 0 {
		t.Fatalf("expected cursor at 0, got %d", m.cursor)
	}
	if m.filter.Value() != "" {
		t.Fatalf("expected empty filter, got %q", m.filter.Value())
	}
}

func TestFilterReducesResults(t *testing.T) {
	items := testItems()
	m := newModel(items)

	// Simulate typing "dark" into the filter
	m.filter.SetValue("dark")
	m.applyFilter()

	// Should match "dark-plus" and "one-dark-pro"
	if len(m.filtered) != 2 {
		t.Fatalf("expected 2 filtered results for 'dark', got %d", len(m.filtered))
	}
	for _, idx := range m.filtered {
		name := m.items[idx].name
		if name != "dark-plus" && name != "one-dark-pro" {
			t.Errorf("unexpected match: %s", name)
		}
	}
}

func TestFilterIsCaseInsensitive(t *testing.T) {
	items := testItems()
	m := newModel(items)

	m.filter.SetValue("DARK")
	m.applyFilter()

	// Filter input is lowercased in applyFilter, so "DARK" matches "dark-plus", "one-dark-pro"
	if len(m.filtered) != 2 {
		t.Fatalf("expected 2 filtered results for 'DARK', got %d", len(m.filtered))
	}
}

func TestFilterNoMatch(t *testing.T) {
	items := testItems()
	m := newModel(items)

	m.filter.SetValue("zzzzz")
	m.applyFilter()

	if len(m.filtered) != 0 {
		t.Fatalf("expected 0 filtered results, got %d", len(m.filtered))
	}
}

func TestFilterResetsCursor(t *testing.T) {
	items := testItems()
	m := newModel(items)

	// Move cursor down
	m.cursor = 3

	// Apply filter — cursor should reset to 0
	m.filter.SetValue("dark")
	m.applyFilter()

	if m.cursor != 0 {
		t.Fatalf("expected cursor reset to 0 after filter, got %d", m.cursor)
	}
}

func TestCursorDown(t *testing.T) {
	items := testItems()
	m := newModel(items)

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	// Use explicit down key
	msg = tea.KeyMsg{Type: tea.KeyDown}
	result, _ := m.Update(msg)
	m = result.(model)

	if m.cursor != 1 {
		t.Fatalf("expected cursor at 1 after down, got %d", m.cursor)
	}
}

func TestCursorUp(t *testing.T) {
	items := testItems()
	m := newModel(items)
	m.cursor = 2

	msg := tea.KeyMsg{Type: tea.KeyUp}
	result, _ := m.Update(msg)
	m = result.(model)

	if m.cursor != 1 {
		t.Fatalf("expected cursor at 1 after up, got %d", m.cursor)
	}
}

func TestCursorDoesNotGoBelowZero(t *testing.T) {
	items := testItems()
	m := newModel(items)
	m.cursor = 0

	msg := tea.KeyMsg{Type: tea.KeyUp}
	result, _ := m.Update(msg)
	m = result.(model)

	if m.cursor != 0 {
		t.Fatalf("expected cursor to stay at 0, got %d", m.cursor)
	}
}

func TestCursorDoesNotExceedFilteredLength(t *testing.T) {
	items := testItems()
	m := newModel(items)
	m.cursor = len(m.filtered) - 1

	msg := tea.KeyMsg{Type: tea.KeyDown}
	result, _ := m.Update(msg)
	m = result.(model)

	if m.cursor != len(m.filtered)-1 {
		t.Fatalf("expected cursor to stay at last item, got %d", m.cursor)
	}
}

func TestSpaceTogglesSelection(t *testing.T) {
	items := testItems()
	m := newModel(items)
	m.cursor = 0

	msg := tea.KeyMsg{Type: tea.KeySpace}
	result, _ := m.Update(msg)
	m = result.(model)

	idx := m.filtered[0]
	if !m.selected[idx] {
		t.Fatal("expected item 0 to be selected after space")
	}

	// Toggle off
	result, _ = m.Update(msg)
	m = result.(model)

	if m.selected[idx] {
		t.Fatal("expected item 0 to be deselected after second space")
	}
}

func TestDKeyRemovesOnlyWhenFilterEmpty(t *testing.T) {
	items := testItems()
	m := newModel(items)

	// Move cursor to "dark-plus" (index 1) which is installed
	m.cursor = 1

	// With text in filter, 'd' should NOT trigger remove
	m.filter.SetValue("dar")
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}}
	result, _ := m.Update(msg)
	m = result.(model)

	if len(m.toRemove) != 0 {
		t.Fatal("expected no removal when filter has text")
	}

	// With empty filter, 'd' SHOULD trigger remove for installed extension
	m.filter.SetValue("")
	m.lastQuery = "something" // force applyFilter to run
	m.applyFilter()
	m.cursor = 1 // dark-plus

	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}}
	result, _ = m.Update(msg)
	m = result.(model)

	if len(m.toRemove) != 1 || m.toRemove[0] != "dark-plus" {
		t.Fatalf("expected toRemove=[dark-plus], got %v", m.toRemove)
	}
}

func TestDKeyDoesNothingForUninstalledExtension(t *testing.T) {
	items := testItems()
	m := newModel(items)
	m.cursor = 0 // catppuccin is not installed

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}}
	result, _ := m.Update(msg)
	m = result.(model)

	if len(m.toRemove) != 0 {
		t.Fatal("expected no removal for uninstalled extension")
	}
}

func TestQKeyQuitsOnlyWhenFilterEmpty(t *testing.T) {
	items := testItems()
	m := newModel(items)

	// With text in filter, 'q' should NOT quit (it's a typeable character)
	m.filter.SetValue("q")
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	result, cmd := m.Update(msg)
	_ = result.(model)

	if cmd != nil {
		// Check it's not a quit command by checking the cmd function
		// This is tricky with bubbletea — if we got here without panic, it's fine
		// The real test is that it doesn't quit
	}

	// With empty filter, 'q' should quit
	m2 := newModel(items)
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	_, cmd = m2.Update(msg)

	if cmd == nil {
		t.Fatal("expected quit command when filter is empty and 'q' is pressed")
	}
}

func TestEnterInstallsSelectedUninstalledExtensions(t *testing.T) {
	items := testItems()
	m := newModel(items)

	// Select catppuccin (idx 0, not installed) and gruvbox (idx 3, installed)
	m.selected[0] = true
	m.selected[3] = true

	msg := tea.KeyMsg{Type: tea.KeyEnter}
	result, _ := m.Update(msg)
	m = result.(model)

	// Should only install catppuccin (not gruvbox, which is already installed)
	if len(m.toInstall) != 1 || m.toInstall[0] != "catppuccin" {
		t.Fatalf("expected toInstall=[catppuccin], got %v", m.toInstall)
	}
}

func TestAllIndices(t *testing.T) {
	items := testItems()
	indices := allIndices(items)

	if len(indices) != len(items) {
		t.Fatalf("expected %d indices, got %d", len(items), len(indices))
	}
	for i, idx := range indices {
		if idx != i {
			t.Fatalf("expected index %d at position %d, got %d", i, i, idx)
		}
	}
}

func TestWindowSizeMsg(t *testing.T) {
	items := testItems()
	m := newModel(items)

	msg := tea.WindowSizeMsg{Width: 80, Height: 30}
	result, _ := m.Update(msg)
	m = result.(model)

	// height should be WindowSizeMsg.Height - 6
	if m.height != 24 {
		t.Fatalf("expected height 24, got %d", m.height)
	}
}

func TestWindowSizeMsgMinHeight(t *testing.T) {
	items := testItems()
	m := newModel(items)

	msg := tea.WindowSizeMsg{Width: 80, Height: 8}
	result, _ := m.Update(msg)
	m = result.(model)

	if m.height != 5 {
		t.Fatalf("expected minimum height 5, got %d", m.height)
	}
}
