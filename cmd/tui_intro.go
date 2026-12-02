package cmd

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Terminal tracing of the official mark at https://leviathanx.org/assets/logo-mark.png.
var leviathanMark = [...]string{
	"      ▄▄▄  ▄▄          ",
	"       ███▄▄███▄       ",
	"   ▄▄███████▀█████▄▄   ",
	" ▀▀▀███▀ ▄▄▄   █▀▀███  ",
	"   ██▀ ███             ",
	"  ▄█▀  ███             ",
	"  ▀  █▄▀██▄        ▄▄▄ ",
	"      ▀▄ █▀███▄▄  ▀▀▀  ",
	"          ▀██▄▄        ",
}

// Each Braille cell represents a 2×4 block of the official cyan silhouette.
var leviathanIntroMark = [...]string{
	"                 ⢢⣀",
	"         ⠐⠲⢶⣶⣶⣶⣤⡀ ⠹⣿⣶⣤⡀",
	"            ⠈⠉⢉⣉⣁⣀⣀⣘⣿⣿⣿⣷⣦⣤⡀",
	"       ⢀⣀⣤⣶⣶⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣟⠿⢶⣦⣄",
	"   ⢀⣀⣤⣶⣿⣿⣿⣿⣿⣿⣿⣿⡿⠿⠿⠿⠶⠝⠛⠿⣿⣿⣿⣷⣤⣭⣿⣿⣦⣄⡀",
	" ⠤⠶⠿⠿⠿⢿⣿⣿⣿⣿⡿⠿⠋⠁  ⣀⣀⣀⣀   ⠙⠻⠿⠿⠿⠿⣿⣿⣿⣿⡦",
	"     ⢀⣿⣿⣿⣿⠟⠁ ⣠⣤⣾⣿⡿⠟⠁   ⠒⠶⣤⣤⠄ ⠘⠉⠁⠿⠋",
	"     ⣸⣿⣿⡟⠁ ⢀⣶⣿⣿⣿⠋        ⠈⠁⣴⡶⠒⠁",
	"    ⢰⣿⣿⡟   ⢸⣿⣿⣿⡏",
	"    ⢸⣿⠋  ⡄ ⢸⣿⣿⣿⣷",
	"    ⣿⠋  ⣼⣷ ⠈⢻⣿⣿⣿⣧⡀",
	"    ⠃   ⠙⢿⣷⡀ ⠙⠿⣿⣿⣿⣦⣄⡀         ⣀⣴⣶⣶⡶⠖⠂",
	"         ⠈⠛⢿⣄ ⠠⣈⠛⠻⠿⣿⣿⣿⣶⣶⣶⠶⠖⠚⠡⠾⠟⠛⠋⠁",
	"            ⠙⠆ ⠘⠿⣷⣦⣄⣀⣀",
	"                 ⠉⠛⠻⠿⠿⠿⠿⠶⠦",
}

const introFrames = 16

type introTick struct{}

func nextIntroFrame() tea.Cmd {
	return tea.Tick(85*time.Millisecond, func(time.Time) tea.Msg { return introTick{} })
}

var introStyles = [...]lipgloss.Style{
	lipgloss.NewStyle().Foreground(lipgloss.Color("#52D4E4")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("#BDFAFF")).Bold(true),
	lipgloss.NewStyle().Foreground(lipgloss.Color("#284259")),
}

func (m *workspace) renderIntro() string {
	rows := leviathanIntroMark[:]
	if m.width < 46 || m.height < 22 {
		rows = leviathanMark[:]
	}

	var mark strings.Builder
	for i, row := range rows {
		cells := []rune(row)
		edge := min(max(m.introFrame*3-i/2, 0), len(cells))
		lead := min(edge+4, len(cells))
		mark.WriteString(introStyles[0].Render(string(cells[:edge])))
		mark.WriteString(introStyles[1].Render(string(cells[edge:lead])))
		shadow := strings.Map(func(r rune) rune {
			if r == ' ' {
				return r
			}
			return '⠄'
		}, string(cells[lead:]))
		mark.WriteString(introStyles[2].Render(shadow))
		mark.WriteByte('\n')
	}

	label := titleStyle.Render("L E V I A T H A N   X")
	hero := lipgloss.JoinVertical(lipgloss.Center, strings.TrimSuffix(mark.String(), "\n"), label)
	skip := mutedStyle.Render("Enter or Esc to skip")
	return lipgloss.Place(m.width, m.height-1, lipgloss.Center, lipgloss.Center, hero) +
		"\n" + lipgloss.PlaceHorizontal(m.width, lipgloss.Center, skip)
}
