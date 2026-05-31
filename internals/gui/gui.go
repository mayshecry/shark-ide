package gui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"shark-ide/internals/ai"
	"shark-ide/internals/folder"
	"shark-ide/internals/highlighting"
)

type FileBuffer struct {
	Name    string
	Path    string
	Content string
}

type Model struct {
	Sidebar   folder.Model
	Editor    textarea.Model
	Buffers   []FileBuffer
	ActiveIdx int
	Width     int
	Height    int
	Ready     bool
	FocusSide bool

	Creating      bool
	CreateInput   textinput.Model
	IsCreatingDir bool

	ShowAI    bool
	AIInput   textinput.Model
	AIResult  string
	AIWorking bool
}

type aiResponseMsg string
type aiErrorMsg error

func NewModel() Model {
	ta := textarea.New()
	ta.Placeholder = "Welcome to Shark-IDE\n\nSelect a file from the explorer to begin editing.\nUse ALT+G to summon the AI assistant."
	ta.ShowLineNumbers = true
	ta.Cursor.Style = lipgloss.NewStyle().Reverse(true)
	ta.Cursor.Blink = false
	ta.SetHeight(20)

	ti := textinput.New()
	ti.Placeholder = "Enter filename or folder name..."

	aiIn := textinput.New()
	aiIn.Placeholder = "Describe the code to generate or refactor..."

	return Model{
		Sidebar:     folder.New("."),
		Editor:      ta,
		ActiveIdx:   -1,
		FocusSide:   true,
		CreateInput: ti,
		AIInput:     aiIn,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case aiResponseMsg:
		m.AIWorking = false
		m.AIResult = string(msg)
		return m, nil
	case aiErrorMsg:
		m.AIWorking = false
		m.AIResult = "Error: " + msg.Error()
		return m, nil

	case tea.KeyMsg:
		if m.ShowAI {
			switch msg.String() {
			case "esc", "alt+g":
				m.ShowAI = false
				m.AIInput.Blur()
				return m, nil
			case "enter":
				if m.AIInput.Value() != "" {
					m.AIWorking = true
					m.AIResult = "Thinking..."
					prompt := m.AIInput.Value()
					contextCode := ""
					if m.ActiveIdx >= 0 {
						contextCode = m.Editor.Value()
					}
					return m, func() tea.Msg {
						resp, err := ai.AskOllama(prompt, contextCode)
						if err != nil {
							return aiErrorMsg(err)
						}
						return aiResponseMsg(resp)
					}
				}
			case "alt+a":
				if m.AIResult != "" && !m.AIWorking && m.ActiveIdx >= 0 {
					m.Buffers[m.ActiveIdx].Content = m.AIResult
					m.Editor.SetValue(m.AIResult)
					m.ShowAI = false
					m.AIResult = ""
					return m, nil
				}
			}
			m.AIInput, cmd = m.AIInput.Update(msg)
			return m, cmd
		}

		if m.Creating {
			switch msg.String() {
			case "enter":
				name := m.CreateInput.Value()
				if name != "" {
					if m.IsCreatingDir {
						_ = os.MkdirAll(name, 0755)
					} else {
						_ = os.WriteFile(name, []byte(""), 0644)
					}
					m.Sidebar = folder.New(".")
				}
				m.Creating = false
				m.CreateInput.Blur()
				return m, nil
			case "esc":
				m.Creating = false
				m.CreateInput.Blur()
				return m, nil
			}
			m.CreateInput, cmd = m.CreateInput.Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "alt+g":
			m.ShowAI = true
			m.AIInput.Focus()
			m.AIInput.SetValue("")
			m.AIResult = ""
			return m, nil
		case "n":
			if m.FocusSide {
				m.Creating = true
				m.IsCreatingDir = false
				m.CreateInput.Focus()
				m.CreateInput.SetValue("")
			}
		case "f":
			if m.FocusSide {
				m.Creating = true
				m.IsCreatingDir = true
				m.CreateInput.Focus()
				m.CreateInput.SetValue("")
			}
		case "tab":
			if len(m.Buffers) > 1 {
				m.ActiveIdx = (m.ActiveIdx + 1) % len(m.Buffers)
				m.updateEditor()
			}
		case "enter":
			if m.FocusSide {
				if item, ok := m.Sidebar.List.SelectedItem().(folder.Item); ok {
					if item.IsDir {
						m.Sidebar = folder.New(item.Path)
						m.Sidebar.List.SetSize(30, m.Height-4)
						return m, nil
					}

					m.openFile(item.Path)

					m.FocusSide = false
					m.Editor.Focus()

					return m, nil
				}
			}
		case "ctrl+s":
			if m.ActiveIdx >= 0 {
				m.Buffers[m.ActiveIdx].Content = m.Editor.Value()
				_ = os.WriteFile(m.Buffers[m.ActiveIdx].Path, []byte(m.Editor.Value()), 0644)
			}
		case "ctrl+x":
			if m.ActiveIdx >= 0 {
				m.Buffers = append(m.Buffers[:m.ActiveIdx], m.Buffers[m.ActiveIdx+1:]...)
				m.ActiveIdx--
				if m.ActiveIdx < 0 && len(m.Buffers) > 0 {
					m.ActiveIdx = 0
				}
				m.updateEditor()
			}
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		sidebarWidth := 30

		m.Sidebar.List.SetSize(sidebarWidth, m.Height-4)

		if !m.Ready {
			m.Editor.SetWidth(m.Width - sidebarWidth - 3)
			m.Editor.SetHeight(m.Height - 2)
			m.Ready = true
		} else {
			m.Editor.SetWidth(m.Width - sidebarWidth - 2)
			m.Editor.SetHeight(m.Height - 2)
		}

	case tea.MouseMsg:
		sidebarWidth := 30
		if msg.X < sidebarWidth {
			m.FocusSide = true
			m.Editor.Blur()

			if msg.Y >= 1 {
				lMsg := msg
				lMsg.Y -= 1

				m.Sidebar.List, cmd = m.Sidebar.List.Update(lMsg)
				cmds = append(cmds, cmd)
				return m, tea.Batch(cmds...)
			}
			return m, nil
		}

		if msg.Type == tea.MouseLeft && msg.Action == tea.MouseActionPress {
			m.FocusSide = false
			m.Editor.Focus()

			if !m.ShowAI && msg.Y == 0 {
				xOffset := sidebarWidth
				for i, b := range m.Buffers {
					tabWidth := len(b.Name) + 4
					if msg.X >= xOffset && msg.X < xOffset+tabWidth {
						m.ActiveIdx = i
						m.updateEditor()
						return m, nil
					}
					xOffset += tabWidth
				}
			}

			if m.ShowAI && m.AIResult != "" && !m.AIWorking {
				if msg.Y == m.Height-1 && msg.X >= 31 && msg.X < 55 {
					m.Buffers[m.ActiveIdx].Content = m.AIResult
					m.Editor.SetValue(m.AIResult)
					m.ShowAI = false
					m.AIResult = ""
					return m, nil
				}
			}
		}
	}

	if m.FocusSide {
		isMouseHandled := false
		if mm, ok := msg.(tea.MouseMsg); ok && mm.X < 30 {
			if mm.Type == tea.MouseWheelUp || mm.Type == tea.MouseWheelDown {
				isMouseHandled = false
			} else {
				isMouseHandled = true
			}
		}

		if !isMouseHandled {
			m.Sidebar.List, cmd = m.Sidebar.List.Update(msg)
			cmds = append(cmds, cmd)
		}

		if m.ActiveIdx >= 0 {
			m.Buffers[m.ActiveIdx].Content = m.Editor.Value()
		}
	}

	if !m.FocusSide {
		m.Editor, cmd = m.Editor.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) openFile(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	name := filepath.Base(path)

	for i, b := range m.Buffers {
		if b.Path == path {
			m.ActiveIdx = i
			m.updateEditor()
			return
		}
	}

	m.Buffers = append(m.Buffers, FileBuffer{Name: name, Path: path, Content: string(content)})
	m.ActiveIdx = len(m.Buffers) - 1
	m.updateEditor()
}

func (m *Model) updateEditor() {
	if m.ActiveIdx >= 0 {
		b := m.Buffers[m.ActiveIdx]
		m.Editor.SetValue(b.Content)
	} else {
		m.Editor.SetValue("")
	}
}

func (m Model) View() string {
	if !m.Ready {
		return "Loading SharkScript IDE..."
	}

	headerStyle := lipgloss.NewStyle().Background(lipgloss.Color("235")).Foreground(lipgloss.Color("252")).Bold(true).Padding(0, 1)
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("135")).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))

	sidebarStyle := lipgloss.NewStyle().Width(30).Border(lipgloss.NormalBorder(), false, true, false, false).BorderForeground(lipgloss.Color("236"))

	if m.FocusSide {
		sidebarStyle = sidebarStyle.BorderForeground(lipgloss.Color("33"))
	}

	version := " Shark-IDE 1.0"
	currFile := "New Buffer"
	if m.ActiveIdx >= 0 {
		currFile = m.Buffers[m.ActiveIdx].Path
	}
	headerText := fmt.Sprintf("%s  File: %s", version, currFile)
	header := headerStyle.Width(m.Width).Render(headerText)

	var editorDisplay string

	if m.Creating {
		editorDisplay = lipgloss.Place(m.Width-31, m.Height-4, lipgloss.Center, lipgloss.Center,
			fmt.Sprintf("Create %s: %s",
				func() string {
					if m.IsCreatingDir {
						return "Folder"
					}
					return "File"
				}(),
				m.CreateInput.View()))
	} else if m.ShowAI && m.AIResult != "" && !m.AIWorking {
		highlightedResult := m.AIResult
		if m.ActiveIdx >= 0 {
			lexer := highlighting.GetLexer(m.Buffers[m.ActiveIdx].Path)
			highlightedResult = highlighting.Highlight(m.AIResult, lexer)
		}
		editorDisplay = highlightedResult
	} else if m.ShowAI {
		m.Editor.Blur()
		m.AIInput.Focus()
		editorDisplay = lipgloss.Place(m.Width-31, m.Height-4, lipgloss.Center, lipgloss.Center,
			fmt.Sprintf("AI Prompt: %s\n\n%s", m.AIInput.View(), m.AIResult))
	} else {
		m.Editor.SetHeight(m.Height - 4)
		if m.ActiveIdx >= 0 {
			editorDisplay = m.renderHighlightedEditor()
		} else {
			editorDisplay = m.Editor.View()
		}
	}

	mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
		sidebarStyle.Height(m.Height-4).Render(m.Sidebar.List.View()),
		lipgloss.NewStyle().Padding(0, 1).Width(m.Width-31).Render(editorDisplay),
	)

	statusLineStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Padding(0, 1)
	statusLine := statusLineStyle.Render(" ")
	if m.AIWorking {
		statusLine = statusLineStyle.Foreground(lipgloss.Color("135")).Render(" 󰚩  Thinking...")
	} else if m.ShowAI && m.AIResult != "" {
		statusLine = statusLineStyle.Foreground(lipgloss.Color("42")).Render(" 󰄬 AI Preview: Press M-A to Accept, ESC to Cancel")
	}

	renderShortcut := func(key, desc string) string {
		return keyStyle.Render(key) + " " + descStyle.Render(desc)
	}

	shortcuts := []string{
		renderShortcut("^S", "Save"),
		renderShortcut("M-G", "AI"),
		renderShortcut("M-A", "Accept"),
		renderShortcut("Tab", "Switch"),
		renderShortcut("^X", "Close"),
		renderShortcut("^C", "Quit"),
	}
	footer := lipgloss.NewStyle().Padding(0, 1).Render(strings.Join(shortcuts, "    "))

	res := lipgloss.JoinVertical(lipgloss.Left,
		header,
		mainContent,
		statusLine,
		footer,
	)

	return res
}

func (m Model) renderHighlightedEditor() string {
	view := m.Editor.View()

	lexer := highlighting.GetLexer(m.Buffers[m.ActiveIdx].Path)
	gutterWidth := 0
	lines := strings.Split(view, "\n")

	for i, line := range lines {
		sepIdx := strings.Index(line, "│")
		if sepIdx != -1 {
			gutterWidth = sepIdx + 2 // Account for the separator and the following space
		}

		contentStart := gutterWidth
		if contentStart > len(line) {
			contentStart = len(line)
		}

		gutter := line[:contentStart]
		code := line[contentStart:]

		highlighted := highlighting.Highlight(code, lexer)
		highlighted = strings.TrimSuffix(highlighted, "\n")
		lines[i] = gutter + highlighted
	}

	return strings.Join(lines, "\n")
}
