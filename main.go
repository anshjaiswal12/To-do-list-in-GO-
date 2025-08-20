package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Define command line flags
	var useGUI = flag.Bool("gui", false, "Launch in GUI mode")
	var help = flag.Bool("help", false, "Show help information")
	
	// Parse command line arguments
	flag.Parse()
	
	// Show help if requested
	if *help {
		showHelp()
		return
	}
	
	// Get the path for the tasks.json file
	// Store it in the same directory as the executable
	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("Error getting executable path: %v\n", err)
		os.Exit(1)
	}
	
	exeDir := filepath.Dir(exePath)
	tasksFile := filepath.Join(exeDir, "tasks.json")
	
	// Create task manager
	taskManager := NewTaskManager(tasksFile)
	
	// Check if we should run in GUI mode
	if *useGUI {
		fmt.Println("GUI mode is temporarily disabled due to build constraints.")
		fmt.Println("Please use CLI mode for now.")
		fmt.Println()
	}
	
	// Default to CLI mode
	fmt.Println("Starting Todo Manager in CLI mode...")
	fmt.Println("GUI mode will be available in future updates")
	fmt.Println()
	
	cli := NewCLI(taskManager)
	cli.Run()
}

// showHelp displays command line usage information
func showHelp() {
	fmt.Println("Todo Manager - A simple task management application")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  todo-manager          - Launch in CLI mode (default)")
	fmt.Println("  todo-manager --gui    - Launch in GUI mode")
	fmt.Println("  todo-manager --help   - Show this help message")
	fmt.Println()
	fmt.Println("CLI Commands:")
	fmt.Println("  add <title>           - Add a new task")
	fmt.Println("  list                  - Show all tasks")
	fmt.Println("  done <id>             - Mark task as completed")
	fmt.Println("  delete <id>           - Remove a task")
	fmt.Println("  help                  - Show available commands")
	fmt.Println("  quit/exit             - Exit the program")
	fmt.Println()
	fmt.Println("Features:")
	fmt.Println("  - Cross-platform (Windows, macOS, Linux)")
	fmt.Println("  - Persistent storage in tasks.json")
	fmt.Println("  - Clean, modern interface")
	fmt.Println("  - Beginner-friendly yet professional")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  todo-manager          # Start CLI mode")
	fmt.Println("  todo-manager --gui    # Start GUI mode")
	fmt.Println()
	fmt.Println("For more information, visit: https://github.com/yourusername/todo-manager")
}
