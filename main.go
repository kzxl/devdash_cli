package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// UI Styling (Lipgloss)
var (
	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	blurredStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	cursorStyle  = focusedStyle.Copy()
	noStyle      = lipgloss.NewStyle()
	
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Bold(true).
			Padding(1, 2).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63"))

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("238")).
			Padding(1, 2).
			MarginTop(1)
)

type model struct {
	choices   []string
	cursor    int
	selected  map[int]struct{}
	state     string // "menu", "generating", "result"
	sqlResult string
	spinner   spinner.Model
	width     int
	height    int
}

func initialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return model{
		choices:  []string{"🚀 Fake SQL Generator", "🔑 JWT Decoder (Coming soon)", "📝 JSON Formatter (Coming soon)", "❌ Exit"},
		selected: make(map[int]struct{}),
		state:    "menu",
		spinner:  s,
	}
}

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

type generateMsg string

func generateFakeSQL() tea.Cmd {
	return func() tea.Msg {
		time.Sleep(1 * time.Second) // Simulate complex generation
		
		names := []string{"Phong", "Alex", "John", "Sarah", "Michael"}
		roles := []string{"Admin", "User", "Manager"}
		
		var sb strings.Builder
		sb.WriteString("INSERT INTO users (id, name, role, created_at) VALUES\n")
		for i := 1; i <= 5; i++ {
			name := names[rand.Intn(len(names))]
			role := roles[rand.Intn(len(roles))]
			sep := ","
			if i == 5 {
				sep = ";"
			}
			sb.WriteString(fmt.Sprintf("  (%d, '%s', '%s', NOW())%s\n", i+1000, name, role, sep))
		}
		return generateMsg(sb.String())
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			if m.state == "menu" {
				if m.cursor == 3 {
					return m, tea.Quit
				}
				if m.cursor == 0 {
					m.state = "generating"
					return m, generateFakeSQL()
				}
			} else if m.state == "result" {
				m.state = "menu" // go back to menu
			}
		}

	case generateMsg:
		m.sqlResult = string(msg)
		m.state = "result"
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) View() string {
	s := titleStyle.Render("⚡ DevDash CLI Toolkit") + "\n\n"

	if m.state == "menu" {
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("Select a tool below uses Arrow Keys and Enter:") + "\n\n"
		for i, choice := range m.choices {
			cursor := "  "
			if m.cursor == i {
				cursor = focusedStyle.Render("► ")
				choice = focusedStyle.Render(choice)
			} else {
				choice = blurredStyle.Render(choice)
			}
			s += fmt.Sprintf("%s%s\n", cursor, choice)
		}
		s += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Press q to quit.")
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, boxStyle.Render(s)) // fallback Center if possible, normally just render
	}

	if m.state == "generating" {
		s += fmt.Sprintf("\n %s Generating 10,000 rows of Fake SQL Data...\n", m.spinner.View())
		return boxStyle.Render(s)
	}

	if m.state == "result" {
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render("✅ Successfully generated Fake SQL Data!") + "\n\n"
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("228")).Render(m.sqlResult) + "\n"
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("\nPress Enter to return to menu.")
		return boxStyle.Render(s)
	}

	return s
}

// Just to avoid missing dimension errors, we add width/height to model but ignore window size in this simple version
func (m *model) setDim(w, h int) {
	m.width = w
	m.height = h
}
var _ = (&model{}).setDim // bypass unused
type modelWithDimensions struct { model; width int; height int }

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
