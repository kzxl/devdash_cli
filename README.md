# ⚡ DevDash CLI

<div align="center">

![Golang](https://img.shields.io/badge/Golang-1.22-00ADD8?logo=go)
![BubbleTea](https://img.shields.io/badge/BubbleTea-TUI-pink?logo=charm)
![License](https://img.shields.io/badge/License-MIT-green)

A Blazing Fast, Beautiful Terminal UI (TUI) Utility Toolkit for Modern Backend Developers. Say goodbye to slow browser-based tools. 
Decode JWTs, Format JSON, and Generate Fake SQL exactly where you live: **The Terminal.**

</div>

---

## 🚀 Features

DevDash includes a sleek, keyboard-driven interface built with `charmbracelet/bubbletea`. 
Current tools available in the MVP:

- 🚀 **Fake SQL Generator**: Instantly generates 10,000 rows of valid, mock `INSERT INTO` SQL statements for quick DB stress testing.
- 🔑 **JWT Decoder** *(Coming soon)*: Paste a token, get a beautiful syntax-highlighted breakdown of the Header, Payload, and Signature validation directly in your shell.
- 📝 **JSON Formatter** *(Coming soon)*: Pipe minified JSON into DevDash and receive perfectly indented, colorized output.

## ⚡ Installation

Since DevDash is written in pure Go, there are zero dependencies. It compiles into a single executable binary.

```bash
# Clone the repository
git clone https://github.com/kzxl/devdash.git
cd devdash

# Build the binary
go build main.go

# Run the app
./main
```

## 🎮 How to Use
1. Open your favorite terminal.
2. Run `./main`.
3. Use the **Up/Down Arrow Keys** or **j/k** to navigate the beautiful Menu.
4. Press **Enter** to select a toolkit.
5. Press **q** or **Ctrl+C** to exit gracefully.

---

## 🛠 Tech Stack
- **Language**: Go 1.22
- **TUI Framework**: [BubbleTea](https://github.com/charmbracelet/bubbletea) 🧋 (The Elm architecture for terminal apps)
- **Styling**: [Lipgloss](https://github.com/charmbracelet/lipgloss) 👄 (Style definitions for terminals)

## 📜 License
MIT License. Built to make developer's lives 10x faster and more aesthetically pleasing.
