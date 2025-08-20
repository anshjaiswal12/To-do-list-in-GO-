package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// CLI handles command-line interface operations
type CLI struct {
	taskManager *TaskManager
}

// NewCLI creates a new CLI instance
func NewCLI(taskManager *TaskManager) *CLI {
	return &CLI{taskManager: taskManager}
}

// Run starts the CLI interactive mode
func (cli *CLI) Run() {
	fmt.Println("=== Todo Manager CLI ===")
	fmt.Println("Commands: add, list, done <id>, delete <id>, quit")
	fmt.Println("Type 'help' for more information")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("todo> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		// Parse and execute command
		if err := cli.executeCommand(input); err != nil {
			fmt.Printf("Error: %v\n", err)
		}

		fmt.Println()
	}
}

// executeCommand parses and executes a single command
func (cli *CLI) executeCommand(input string) error {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil
	}

	command := strings.ToLower(parts[0])

	switch command {
	case "add":
		return cli.handleAdd(parts[1:])
	case "list":
		return cli.handleList()
	case "done":
		return cli.handleDone(parts[1:])
	case "delete":
		return cli.handleDelete(parts[1:])
	case "help":
		return cli.handleHelp()
	case "quit", "exit":
		fmt.Println("Goodbye!")
		os.Exit(0)
		return nil
	default:
		return fmt.Errorf("unknown command: %s. Type 'help' for available commands", command)
	}
}

// handleAdd processes the add command
func (cli *CLI) handleAdd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: add <task title>")
	}

	title := strings.Join(args, " ")
	if err := cli.taskManager.AddTask(title); err != nil {
		return err
	}

	fmt.Printf("✓ Added task: %s\n", title)
	return nil
}

// handleList displays all tasks
func (cli *CLI) handleList() error {
	fmt.Println(cli.taskManager.ListTasks())
	return nil
}

// handleDone marks a task as completed
func (cli *CLI) handleDone(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: done <task_id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	if err := cli.taskManager.MarkTaskDone(id); err != nil {
		return err
	}

	fmt.Printf("✓ Marked task %d as done\n", id)
	return nil
}

// handleDelete removes a task
func (cli *CLI) handleDelete(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: delete <task_id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid task ID: %s", args[0])
	}

	if err := cli.taskManager.DeleteTask(id); err != nil {
		return err
	}

	fmt.Printf("✓ Deleted task %d\n", id)
	return nil
}

// handleHelp displays available commands
func (cli *CLI) handleHelp() error {
	fmt.Println("Available commands:")
	fmt.Println("  add <title>     - Add a new task")
	fmt.Println("  list            - Show all tasks")
	fmt.Println("  done <id>       - Mark task as completed")
	fmt.Println("  delete <id>     - Remove a task")
	fmt.Println("  help            - Show this help message")
	fmt.Println("  quit/exit       - Exit the program")
	return nil
}
