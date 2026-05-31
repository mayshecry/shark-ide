# 🦈 Shark-IDE

Shark-IDE is a high-performance, terminal-based Integrated Development Environment (TUI) built in Go using the Bubble Tea framework. It is specifically designed to provide a seamless editing experience for system orchestration and network analysis, featuring native support for **SharkScript**.

## 🚀 Features

- **AI-Powered Coding**: Integrated AI assistant via Ollama (using the `gemma4` model) to generate, refactor, and explain code directly within the editor.
- **Syntax Highlighting**: Robust highlighting powered by Chroma, including a custom lexer for SharkScript (`.shark` files).
- **File Explorer**: A built-in sidebar for navigating directories, creating files, and managing project structures.
- **Multi-Buffer Interface**: Support for multiple open files with a tabbed interface and quick switching.
- **Mouse Support**: Navigate the sidebar and switch between file buffers using mouse clicks.
- **Domain Specific**: Optimized for the SharkScript language used in network packet analysis and automation.

## ⌨️ Keybindings

### Navigation & General
| Key | Action |
|-----|--------|
| `Tab` | Switch between open file buffers |
| `Ctrl + C` / `Q` | Quit Shark-IDE |
| `Enter` | Open file or directory in Sidebar |

### Editor Actions
| Key | Action |
|-----|--------|
| `Ctrl + S` | Save the current buffer to disk |
| `Ctrl + X` | Close the current buffer |
| `n` | Create a new file (when Sidebar is focused) |
| `f` | Create a new folder (when Sidebar is focused) |

### AI Assistant
| Key | Action |
|-----|--------|
| `Alt + G` | Summon/Dismiss the AI Assistant |
| `Enter` | Send prompt to AI |
| `Alt + A` | Accept AI-generated code into the current buffer |
| `Esc` | Cancel AI preview or dismiss prompt |

## 🛠️ Installation & Requirements

### Prerequisites
- **Go**: 1.21 or higher.
- **Ollama**: Required for AI features. Ensure Ollama is installed and running locally.

### Running the IDE
1. Clone the repository.
2. Ensure Ollama is running: `ollama serve`.
3. Run the application:
   ```bash
   go run main.go
   ```

## 📂 Project Structure

- `main.go`: Entry point and TUI initialization.
- `internals/gui/`: Core UI logic and editor management.
- `internals/ai/`: Integration with Ollama for AI-assisted coding.
- `internals/highlighting/`: Chroma lexer configurations and SharkScript support.
- `internals/folder/`: Sidebar and filesystem navigation logic.

## 📝 Language Support: SharkScript

Shark-IDE provides first-class support for `.shark` files. This includes keyword highlighting for system actions (`EXEC`, `BashKILL_PID`), networking (`HTTP`, `SPOOF`, `REDIRECT`), and logic flow (`PARALLEL LOOP`, `IF`, `WHILE`).

---
*Built with ❤️ using the Charmbracelet ecosystem.*