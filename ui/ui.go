package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"nmclean/scanner"
	"nmclean/sizer"
	"nmclean/types"
)

type model struct {
	modules      []types.NodeModule
	cursor       int
	scanning     bool
	sizing       bool
	deleting     bool
	dryRun       bool
	quitting     bool
	confirming   bool
	scanner      *scanner.Scanner
	sizer        *sizer.Sizer
	ctx          context.Context
	path         string
	totalScanned int
	totalSized   int
}

type scanMsg struct {
	modules []types.NodeModule
	err     error
}
type sizeMsg struct{ results []types.SizeResult }
type deleteMsg struct{ result types.DeleteResult }

func (m model) Init() tea.Cmd {
	return scanCmd(m.ctx, m.path, m.scanner)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.modules)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Space):
			if !m.scanning && !m.sizing && !m.deleting {
				m.modules[m.cursor].Selected = !m.modules[m.cursor].Selected
			}
		case key.Matches(msg, keys.Enter):
			if !m.scanning && !m.sizing && !m.deleting {
				m.confirming = true
			}
		case key.Matches(msg, keys.Yes):
			if m.confirming {
				m.quitting = true
				return m, tea.Quit
			}
		case key.Matches(msg, keys.No):
			if m.confirming {
				m.confirming = false
			}
		case key.Matches(msg, keys.SelectAll):
			if !m.scanning && !m.sizing && !m.deleting {
				for i := range m.modules {
					m.modules[i].Selected = true
				}
			}
		}
	case scanMsg:
		if msg.err != nil {
			m.quitting = true
			return m, tea.Quit
		}
		m.modules = msg.modules
		m.scanning = false
		m.sizing = true
		return m, sizeCmd(m.ctx, m.modules, m.sizer)
	case sizeMsg:
		for _, result := range msg.results {
			for i, mod := range m.modules {
				if mod.Path == result.Path {
					m.modules[i].Size = result.Size
					break
				}
			}
		}
		m.sizing = false
		return m, nil
	case deleteMsg:
		return m, nil
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	var b strings.Builder

	if m.scanning {
		b.WriteString("Scanning for node_modules...\n")
	} else if m.sizing {
		b.WriteString("Calculating sizes...\n")
	} else if m.deleting {
		b.WriteString("Deleting selected directories...\n")
	} else if m.confirming {
		b.WriteString("Confirm deletion? (y/n)\n")
		for _, mod := range m.modules {
			if mod.Selected {
				b.WriteString(fmt.Sprintf("  %s (%s)\n", mod.Path, formatSize(mod.Size)))
			}
		}
		b.WriteString("\nPress y to confirm, n to cancel.\n")
	} else {
		b.WriteString("Found node_modules directories:\n\n")
		b.WriteString(fmt.Sprintf("%-3s %-3s %-60s %10s\n", "", "", "Path", "Size"))
		b.WriteString(strings.Repeat("-", 76) + "\n")

		for i, mod := range m.modules {
			cursor := " "
			if m.cursor == i {
				cursor = ">"
			}

			checked := " "
			if mod.Selected {
				checked = "x"
			}

			path := mod.Path
			if len(path) > 60 {
				path = path[:57] + "..."
			}
			b.WriteString(fmt.Sprintf("%-3s %-3s %-60s %10s\n", cursor, "["+checked+"]", path, formatSize(mod.Size)))
		}

		b.WriteString("\nUse ↑/↓ to navigate, space to select, a to select all, enter to delete, q to quit.\n")
	}

	return b.String()
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

type keyMap struct {
	Up        key.Binding
	Down      key.Binding
	Space     key.Binding
	Enter     key.Binding
	Quit      key.Binding
	Yes       key.Binding
	No        key.Binding
	SelectAll key.Binding
}

func scanCmd(ctx context.Context, path string, s *scanner.Scanner) tea.Cmd {
	return func() tea.Msg {
		results := s.Scan(ctx, path)
		var modules []types.NodeModule
		for result := range results {
			if result.Error != nil {
				return scanMsg{modules: nil, err: result.Error}
			}
			modules = append(modules, result.Modules...)
		}
		return scanMsg{modules: modules}
	}
}

func sizeCmd(ctx context.Context, modules []types.NodeModule, s *sizer.Sizer) tea.Cmd {
	return func() tea.Msg {
		paths := make(chan string, len(modules))
		for _, mod := range modules {
			paths <- mod.Path
		}
		close(paths)
		resultsCh := s.Size(ctx, paths)
		var results []types.SizeResult
		for result := range resultsCh {
			results = append(results, result)
		}
		return sizeMsg{results: results}
	}
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Space: key.NewBinding(
		key.WithKeys(" "),
		key.WithHelp("space", "select"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm delete"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Yes: key.NewBinding(
		key.WithKeys("y"),
		key.WithHelp("y", "yes"),
	),
	No: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "no"),
	),
	SelectAll: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "select all"),
	),
}

func Run(path string, dryRun bool, ctx context.Context) ([]types.NodeModule, error) {
	m := model{
		scanning: true,
		dryRun:   dryRun,
		scanner:  scanner.New(),
		sizer:    sizer.New(),
		ctx:      ctx,
		path:     path,
	}

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}

	m = finalModel.(model)
	return m.modules, nil
}
