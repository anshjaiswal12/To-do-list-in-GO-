# Todo Manager

A professional, cross-platform To-Do List Manager built in Go with both CLI and GUI interfaces. Perfect for beginners learning Go while demonstrating production-ready code quality.

## ✨ Features

- **Dual Interface**: Command-line (CLI) and graphical (GUI) modes
- **Persistent Storage**: Tasks are automatically saved to `tasks.json`
- **Cross-Platform**: Works on Windows, macOS, and Linux
- **Clean Architecture**: Modular design with separate packages for different concerns
- **Professional Quality**: Production-ready code with proper error handling

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or later
- Git (for cloning)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/todo-manager.git
   cd todo-manager
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Build the application**
   ```bash
   go build -o todo-manager.exe .  # Windows
   go build -o todo-manager .      # macOS/Linux
   ```

## 🎯 Usage

### CLI Mode (Default)

Launch the application without flags to use the command-line interface:

```bash
./todo-manager
```

**Available Commands:**
- `add <title>` - Add a new task
- `list` - Show all tasks
- `done <id>` - Mark task as completed
- `delete <id>` - Remove a task
- `help` - Show available commands
- `quit` or `exit` - Exit the program

**Example CLI Session:**
```
=== Todo Manager CLI ===
Commands: add, list, done <id>, delete <id>, quit
Type 'help' for more information

todo> add Buy groceries
✓ Added task: Buy groceries

todo> add Call dentist
✓ Added task: Call dentist

todo> list
ID   Status   Title                                              Created
---- -------- -------------------------------------------------- --------------------
1    Pending  Buy groceries                                      2024-01-15 14:30
2    Pending  Call dentist                                       2024-01-15 14:31

todo> done 1
✓ Marked task 1 as done

todo> list
ID   Status   Title                                              Created
---- -------- -------------------------------------------------- --------------------
1    Done     Buy groceries                                      2024-01-15 14:30
2    Pending  Call dentist                                       2024-01-15 14:31
```

### GUI Mode

Launch the graphical interface using the `--gui` flag:

```bash
./todo-manager --gui
```

**GUI Features:**
- Clean, modern interface built with Fyne
- Add tasks via text input
- Check/uncheck tasks to mark as complete
- Delete tasks with confirmation dialog
- Responsive design that works on all screen sizes

### Help Information

Get detailed usage information:

```bash
./todo-manager --help
```

## 🏗️ Project Structure

```
todo-manager/
├── main.go          # Entry point with CLI/GUI mode switching
├── tasks.go         # Core task management and storage
├── cli.go           # Command-line interface implementation
├── gui.go           # Graphical user interface (Fyne)
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
├── tasks.json       # Persistent task storage (auto-generated)
└── README.md        # This file
```

## 🔧 Technical Details

### Dependencies

- **Standard Library**: JSON handling, file I/O, command-line parsing
- **Fyne v2**: Cross-platform GUI framework for the desktop interface

### Architecture

- **Modular Design**: Separate packages for tasks, CLI, and GUI
- **Single Responsibility**: Each component handles one aspect of the application
- **Error Handling**: Comprehensive error handling with user-friendly messages
- **Data Persistence**: Automatic JSON serialization/deserialization

### Data Model

```go
type Task struct {
    ID        int       `json:"id"`        // Auto-incremented identifier
    Title     string    `json:"title"`     // Task description
    Completed bool      `json:"completed"` // Completion status
    CreatedAt time.Time `json:"created_at"` // Creation timestamp
}
```

## 🌟 Key Learning Points

This project demonstrates several important Go concepts:

1. **Package Organization**: Clean separation of concerns
2. **Interface Design**: CLI and GUI both use the same task manager
3. **Error Handling**: Proper error propagation and user feedback
4. **JSON Serialization**: Working with structured data
5. **Command-Line Parsing**: Using the `flag` package
6. **Cross-Platform GUI**: Building desktop applications with Fyne
7. **File I/O**: Reading and writing persistent data

## 🚀 Building for Distribution

### Windows
```bash
go build -ldflags="-s -w" -o todo-manager.exe .
```

### macOS
```bash
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o todo-manager-mac .
```

### Linux
```bash
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o todo-manager-linux .
```

## 🤝 Contributing

This project is designed to be educational and beginner-friendly. Contributions are welcome!

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📝 License

This project is open source and available under the [MIT License](LICENSE).

## 🙏 Acknowledgments

- Built with [Fyne](https://fyne.io/) for cross-platform GUI
- Inspired by the need for beginner-friendly Go projects
- Designed for educational purposes and portfolio showcase

## 📞 Support

If you have questions or run into issues:

1. Check the [Issues](https://github.com/yourusername/todo-manager/issues) page
2. Create a new issue with detailed information
3. Include your operating system and Go version

---

**Happy coding! 🎉**

This project is perfect for:
- Learning Go fundamentals
- Understanding package organization
- Building cross-platform applications
- Showcasing programming skills on GitHub/LinkedIn
- Teaching others about Go development
