package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	pendingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8")) // not yet typed
	correctStyle = lipgloss.NewStyle()                                 // default color in terminal
	wrongStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Underline(true)
	cursorStyle  = lipgloss.NewStyle().Reverse(true)
)

type model struct {
	target     []rune // text should be typed
	typed      []rune // text typed by user at the moment
	start      time.Time
	elapsed    time.Duration
	started    bool
	finished   bool
	keystrokes int
	mistakes   int
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		if m.started && !m.finished {
			m.elapsed = time.Since(m.start)
		}
		return m, tick()

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyTab:
			return newModel(), nil

		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit

		case tea.KeyBackspace:
			if !m.finished && len(m.typed) > 0 {
				m.typed = m.typed[:len(m.typed)-1]
			}

		case tea.KeyRunes, tea.KeySpace:
			if len(m.typed) >= len(m.target) {
				break
			}

			if !m.started {
				m.started = true
				m.start = time.Now()
			}

			for _, r := range msg.Runes {
				if len(m.typed) >= len(m.target) {
					break
				}

				m.keystrokes++
				if r != m.target[len(m.typed)] {
					m.mistakes++
				}

				m.typed = append(m.typed, r)
			}

			if len(m.typed) == len(m.target) {
				m.finished = true
				m.elapsed = time.Since(m.start)
			}

			return m, nil
		}
	}

	return m, nil
}

func (m model) View() string {
	var b strings.Builder
	for i, r := range m.target {
		ch := string(r)
		switch {
		case i < len(m.typed) && m.typed[i] == r:
			b.WriteString(correctStyle.Render(ch))

		case i < len(m.typed):
			b.WriteString(wrongStyle.Render(ch))

		case i == len(m.typed):
			b.WriteString(cursorStyle.Render(ch))

		default:
			b.WriteString(pendingStyle.Render(ch))
		}
	}

	s := fmt.Sprintf("%.1fs %.0f wpm\n\n", m.elapsed.Seconds(), m.wpm()) + b.String()

	if m.finished {
		s += fmt.Sprintf(
			"\n\nwpm %.0f\nbruto %.0f\nprec %.0f%%\ntempo %.1fs\n\ntab para reiniciar - esc para sair",
			m.wpm(), m.rawWPM(), m.accurancy(), m.elapsed.Seconds(),
		)
	}

	return s
}

func (m model) correctChars() int {
	n := 0
	for i, r := range m.typed {
		if r == m.target[i] {
			n++
		}
	}

	return n
}

func (m model) wpm() float64 {
	min := m.elapsed.Minutes()
	if min == 0 {
		return 0
	}

	return float64(m.correctChars()) / 5 / min
}

func (m model) rawWPM() float64 {
	min := m.elapsed.Minutes()
	if min == 0 {
		return 0
	}

	return float64(len(m.typed)) / 5 / min
}

func (m model) accurancy() float64 {
	if m.keystrokes == 0 {
		return 100
	}

	return float64(m.keystrokes-m.mistakes) / float64(m.keystrokes) * 100
}

func newModel() model {
	return model{target: []rune("O macaco digita rápido no teclado")}
}

func main() {
	m := newModel()

	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
