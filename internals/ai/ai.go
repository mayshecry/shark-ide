package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
)

type OllamaResponse struct {
	Response string `json:"response"`
}

type pullUpdate struct {
	Status    string `json:"status"`
	Total     int64  `json:"total"`
	Completed int64  `json:"completed"`
}

type pullModel struct {
	progress progress.Model
	status   string
	err      error
	reader   *json.Decoder
	body     io.ReadCloser
}

func (m pullModel) Init() tea.Cmd {
	return func() tea.Msg {
		url := "http://localhost:11434/api/pull"
		payload := map[string]string{"name": "gemma4"}
		jsonData, _ := json.Marshal(payload)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("ollama pull failed with status: %d", resp.StatusCode)
		}
		return resp.Body
	}
}

func (m pullModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case io.ReadCloser:
		m.body = msg
		m.reader = json.NewDecoder(msg)
		return m, m.nextUpdate()
	case pullUpdate:
		m.status = msg.Status
		var cmd tea.Cmd
		if msg.Total > 0 {
			cmd = m.progress.SetPercent(float64(msg.Completed) / float64(msg.Total))
		}
		if msg.Status == "success" {
			if m.body != nil {
				m.body.Close()
			}
			return m, tea.Quit
		}
		return m, tea.Batch(cmd, m.nextUpdate())
	case error:
		m.err = msg
		return m, tea.Quit
	case progress.FrameMsg:
		newModel, cmd := m.progress.Update(msg)
		m.progress = newModel.(progress.Model)
		return m, cmd
	}
	return m, nil
}

func (m pullModel) nextUpdate() tea.Cmd {
	return func() tea.Msg {
		var update pullUpdate
		if err := m.reader.Decode(&update); err != nil {
			if err == io.EOF {
				return pullUpdate{Status: "success"}
			}
			return err
		}
		return update
	}
}

func (m pullModel) View() string {
	if m.err != nil {
		return fmt.Sprintf("\n  Error: %v\n\n", m.err)
	}
	return fmt.Sprintf("\n  Ensuring gemma4 is available...\n\n  %s\n\n  %s\n\n", m.progress.View(), m.status)
}

func modelExists(name string) bool {
	resp, err := http.Get("http://localhost:11434/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var tags struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return false
	}

	for _, m := range tags.Models {
		if strings.HasPrefix(m.Name, name) {
			return true
		}
	}
	return false
}

func EnsureModel() {
	if modelExists("gemma4") {
		return
	}
	m := pullModel{
		progress: progress.New(progress.WithDefaultGradient()),
		status:   "Contacting Ollama...",
	}
	m.progress.Width = 50
	_, _ = tea.NewProgram(m).Run()
}

func AskOllama(prompt string, context string) (string, error) {
	url := "http://localhost:11434/api/generate"

	instruction := "PERSONA: You are Gemini Code Assist, a very experienced and world class software engineering coding assistant.\n" +
		"OBJECTIVE: Your task is to answer questions and provide insightful answers with code quality and clarity. " +
		"Aim to be thorough in your review, and offer code suggestions where improvements in the code can be made.\n" +
		"STRICT ROLE: You are a Code Replacement Engine.\n" +
		"STRICT REQUIREMENT: Provide ONLY the source code requested. " +
		"NO markdown backticks, NO explanations, NO preamble, NO conversation. " +
		"Your output MUST be raw code that can be saved directly to a file.\n\n"

	fullPrompt := instruction + "User Request: " + prompt
	if context != "" {
		fullPrompt += "\n\nExisting File Context to Replace:\n" + context
	}
	payload := map[string]interface{}{
		"model":  "gemma4",
		"prompt": fullPrompt,
		"stream": false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var ollamaResp OllamaResponse
	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		return "", err
	}

	res := ollamaResp.Response
	if strings.Contains(res, "```") {
		parts := strings.Split(res, "```")
		if len(parts) >= 3 {
			res = parts[1]
			if firstNewline := strings.Index(res, "\n"); firstNewline != -1 {
				firstLine := strings.TrimSpace(res[:firstNewline])
				if !strings.Contains(firstLine, " ") && len(firstLine) < 10 {
					res = res[firstNewline+1:]
				}
			}
		}
	}

	return strings.TrimSpace(res), nil
}
