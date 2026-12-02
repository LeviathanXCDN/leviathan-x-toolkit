package cmd

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	titleStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#68DDE8")).Bold(true)
	bodyStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#DCE4EE"))
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A8BC"))
	activeStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#102837")).Background(lipgloss.Color("#68DDE8")).Bold(true)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF9199"))
	dividerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#36536C"))
)

func (m *workspace) contentWidth() int {
	return max(1, min(m.width-4, 116))
}

func (m *workspace) resultHeight() int { return max(1, m.height-8) }

func (m *workspace) wrapResult() {
	m.lines = strings.Split(lipgloss.Wrap(m.result, m.contentWidth(), "/?&"), "\n")
}

func (m *workspace) View() tea.View {
	view := tea.NewView("")
	view.AltScreen = true
	if m.width < 34 || m.height < 12 {
		view.Content = lipgloss.NewStyle().MaxHeight(max(1, m.height)).Render(
			lipgloss.Wrap("Resize to 34 × 12. Esc quits from the menu.", max(1, m.width), ""))
		return view
	}
	if m.screen == introScreen {
		view.Content = m.renderIntro()
		return view
	}
	width := m.contentWidth()
	header := titleStyle.Render("FENRIR") + mutedStyle.Render("  /  LEVIATHAN X")
	if m.quota != "" && lipgloss.Width(header)+lipgloss.Width(m.quota)+2 <= width {
		header = lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(width-lipgloss.Width(m.quota)).Render(header), mutedStyle.Render(m.quota))
	}
	divider := dividerStyle.Render(strings.Repeat("─", width))
	body, footer := m.screenContent(width)
	body = lipgloss.NewStyle().Height(m.height - 5).MaxHeight(m.height - 5).Render(lipgloss.Wrap(body, width, "/?&"))
	footer = mutedStyle.Render(lipgloss.NewStyle().MaxWidth(width).Render(footer))
	view.Content = lipgloss.NewStyle().PaddingLeft(2).Render(strings.Join([]string{header, divider, body, divider, footer}, "\n"))
	return view
}

func (m *workspace) screenContent(width int) (string, string) {
	switch m.screen {
	case browseScreen:
		footer := "←→ groups · ↑↓ tools · Enter · Ctrl+K key · Q quit"
		if width < 50 {
			footer = "←→ ↑↓ · Enter · Ctrl+K key · Q"
		}
		return m.renderBrowse(width), footer
	case inputScreen:
		hint := m.op.Description + "\n" + m.op.CreditHint(m.input, 1)
		if m.op.Name == "search" {
			hint += "\nport:  country:  asn:  org:  product:  tag:  cve:  kev:  has_vuln:"
		}
		if m.op.RequiresScope(m.input) {
			hint += "\nEnter runs this lookup within your authorized scope."
		}
		return m.renderInput(m.op.Label, "Enter "+string(m.op.Input), hint, m.input, width), "Enter run · Ctrl+U clear · Esc back"
	case keyScreen:
		hidden := ""
		if m.input != "" {
			hidden = "••••••••"
		}
		return m.renderInput("Leviathan X API key", "lev_…", "The key is verified without using a credit. LEVIATHAN_API_KEY takes precedence.", hidden, width), "Enter verify · Ctrl+U clear · Esc"
	case workingScreen:
		label := m.op.Label
		if label == "" {
			label = "Verify API key"
		}
		return "\n" + titleStyle.Render(label) + "\n\n" + mutedStyle.Render("Waiting for Leviathan X…"), "Esc cancel"
	case resultScreen:
		return m.renderResult(width)
	default:
		return "", ""
	}
}

func (m *workspace) renderBrowse(width int) string {
	group := m.groups[m.group]
	selected := group.items[m.cursor]
	heading := fmt.Sprintf("%s  %d/%d", group.name, m.group+1, len(m.groups))
	var rows []string
	for i, operation := range group.items {
		prefix := "  "
		if i == m.cursor {
			prefix = "› "
			rows = append(rows, titleStyle.Render(prefix+ansi.Truncate(operation.Label, width-2, "…")))
		} else {
			rows = append(rows, bodyStyle.Render(prefix+ansi.Truncate(operation.Label, width-2, "…")))
		}
	}
	menu := strings.Join(rows, "\n")
	if width >= 70 {
		tabs := make([]string, 0, len(m.groups))
		for i, section := range m.groups {
			style := mutedStyle
			if i == m.group {
				style = activeStyle
			}
			tabs = append(tabs, style.Render(" "+section.name+" "))
		}
		if line := strings.Join(tabs, " "); lipgloss.Width(line) <= width {
			heading = line
		}
		detail := titleStyle.Render(selected.Label) + "\n\n" + bodyStyle.Render(selected.Description) +
			"\n" + mutedStyle.Render(selected.CreditHint("", 1))
		if selected.Input != "" {
			detail += "\n\n" + mutedStyle.Render("Input · "+string(selected.Input))
		}
		menu = lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(34).Render(menu),
			lipgloss.Wrap(detail, width-34, ""))
	}
	if m.height-5 < len(rows)+2 {
		return heading + "\n" + menu
	}
	return heading + "\n\n" + menu
}

func (m *workspace) renderInput(label, placeholder, hint, input string, width int) string {
	field := mutedStyle.Render(placeholder)
	if input != "" {
		parts := strings.Split(lipgloss.Wrap(input, max(width-5, 1), "/?&"), "\n")
		field = bodyStyle.Render(parts[len(parts)-1])
		if len(parts) > 1 {
			field = "…" + field
		}
	}
	result := titleStyle.Render(label) + "\n\n" + titleStyle.Render("› ") + field + titleStyle.Render("▏")
	if m.notice != "" {
		return result + "\n\n" + errorStyle.Render(m.notice)
	}
	return result + "\n\n" + mutedStyle.Render(hint)
}

func (m *workspace) renderResult(width int) (string, string) {
	lines := m.lines
	height := m.resultHeight()
	start := min(m.scroll, max(0, len(lines)-height))
	end := min(start+height, len(lines))
	heading := titleStyle.Render("Response")
	if m.failed {
		heading = errorStyle.Render("Request failed")
	}
	if len(lines) > height {
		heading += mutedStyle.Render(fmt.Sprintf("  ·  %d–%d / %d", start+1, end, len(lines)))
	}
	footer := "↑↓ scroll · Esc back"
	if width < 42 {
		footer = "↑↓ · Esc back"
	}
	if m.pagination.previous || m.pagination.next {
		keys := "←/→ page"
		if !m.pagination.previous {
			keys = "→ next page"
		}
		if !m.pagination.next {
			keys = "← previous page"
		}
		footer += " · " + keys
	}
	if m.op.Input != "" && width >= 60 {
		footer += " · E edit"
	}
	return heading + "\n\n" + bodyStyle.Render(strings.Join(lines[start:end], "\n")), footer
}
