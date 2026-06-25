package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/thejones/zi/internal/zed"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "manage",
	Aliases: []string{"mgmt"},
	Short:   "Browse and manage extensions interactively",
	Long: `Interactive extension browser with filtering and multi-select.

Keys:
  Type        Filter extensions
  ↑/↓         Navigate
  Space       Toggle selection
  Enter       Install selected extensions
  d           Remove highlighted extension (if installed)
  Esc/q       Quit`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := zed.EnsureRepo(); err != nil {
			return err
		}
		extensions, err := listAvailable()
		if err != nil {
			return err
		}
		p := tea.NewProgram(newModel(extensions), tea.WithAltScreen())
		final, err := p.Run()
		if err != nil {
			return err
		}
		m := final.(model)
		if len(m.toInstall) > 0 {
			fmt.Println()
			for _, name := range m.toInstall {
				if err := InstallExtension(name); err != nil {
					fmt.Fprintf(os.Stderr, "  ❌ %s: %v\n", name, err)
				}
			}
		}
		if len(m.toRemove) > 0 {
			fmt.Println()
			for _, name := range m.toRemove {
				if err := RemoveExtension(name); err != nil {
					fmt.Fprintf(os.Stderr, "  ❌ %s: %v\n", name, err)
				}
			}
		}
		return nil
	},
}

type extItem struct {
	name      string
	installed bool
	dev       bool
}

type model struct {
	items      []extItem
	filtered   []int
	cursor     int
	selected   map[int]bool
	filter     textinput.Model
	lastQuery  string
	toInstall  []string
	toRemove   []string
	height     int
	offset     int
}

func newModel(items []extItem) model {
	ti := textinput.New()
	ti.Placeholder = "Filter extensions..."
	ti.Focus()
	return model{
		items:    items,
		filtered: allIndices(items),
		selected: make(map[int]bool),
		filter:   ti,
		height:   20,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height - 6 // room for header + footer
		if m.height < 5 {
			m.height = 5
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "q":
			if m.filter.Value() == "" {
				return m, tea.Quit
			}

		case "up", "ctrl+p":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.offset {
					m.offset = m.cursor
				}
			}
			return m, nil

		case "down", "ctrl+n":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				if m.cursor >= m.offset+m.height {
					m.offset = m.cursor - m.height + 1
				}
			}
			return m, nil

		case " ":
			if len(m.filtered) > 0 {
				idx := m.filtered[m.cursor]
				m.selected[idx] = !m.selected[idx]
			}
			return m, nil

		case "d":
			if len(m.filtered) > 0 {
				idx := m.filtered[m.cursor]
				if m.items[idx].installed {
					m.toRemove = append(m.toRemove, m.items[idx].name)
					return m, tea.Quit
				}
			}
			return m, nil

		case "enter":
			for idx, sel := range m.selected {
				if sel && !m.items[idx].installed {
					m.toInstall = append(m.toInstall, m.items[idx].name)
				}
			}
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m *model) applyFilter() {
	query := strings.ToLower(m.filter.Value())
	if query == m.lastQuery {
		return
	}
	m.lastQuery = query
	m.filtered = m.filtered[:0]
	for i, item := range m.items {
		if query == "" || strings.Contains(item.name, query) {
			m.filtered = append(m.filtered, i)
		}
	}
	m.cursor = 0
	m.offset = 0
}

var (
	styleSelected  = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	styleInstalled = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	styleDim       = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

func (m model) View() string {
	var b strings.Builder

	b.WriteString("  " + m.filter.View() + "\n\n")

	end := m.offset + m.height
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	for vi := m.offset; vi < end; vi++ {
		idx := m.filtered[vi]
		item := m.items[idx]

		cursor := "  "
		if vi == m.cursor {
			cursor = "▸ "
		}

		check := "  "
		if m.selected[idx] {
			check = styleSelected.Render("● ")
		} else if item.installed {
			if item.dev {
				check = styleInstalled.Render("◆ ")
			} else {
				check = styleInstalled.Render("✓ ")
			}
		}

		line := cursor + check + item.name
		b.WriteString(line + "\n")
	}

	status := fmt.Sprintf("\n  %d extensions", len(m.filtered))
	sel := 0
	for _, s := range m.selected {
		if s {
			sel++
		}
	}
	if sel > 0 {
		status += fmt.Sprintf(" · %d selected", sel)
	}
	b.WriteString(styleDim.Render(status))
	b.WriteString(styleDim.Render("\n  space:select  enter:install  d:remove  esc:quit"))

	return b.String()
}

func listAvailable() ([]extItem, error) {
	entries, err := os.ReadDir(zed.AvailableExtensionsDir())
	if err != nil {
		return nil, fmt.Errorf("cannot read extensions dir: %w", err)
	}

	items := make([]extItem, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		items = append(items, extItem{
			name:      name,
			installed: zed.IsInstalled(name),
			dev:       zed.IsDevInstalled(name),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].name < items[j].name
	})
	return items, nil
}

func allIndices(items []extItem) []int {
	indices := make([]int, len(items))
	for i := range items {
		indices[i] = i
	}
	return indices
}

func init() {
	rootCmd.AddCommand(listCmd)
}
