package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Task represents a single todo item
type Task struct {
	ID        int       `json:"id"`         // Unique identifier for the task
	Title     string    `json:"title"`      // Task description
	Completed bool      `json:"completed"`  // Whether the task is done
	CreatedAt time.Time `json:"created_at"` // When the task was created
}

// TaskManager handles all task operations
type TaskManager struct {
	Tasks    []Task `json:"tasks"`   // Slice of all tasks
	NextID   int    `json:"next_id"` // Auto-incrementing ID counter
	filePath string // Path to the JSON storage file
}

// NewTaskManager creates a new task manager instance
func NewTaskManager(filePath string) *TaskManager {
	tm := &TaskManager{
		Tasks:    make([]Task, 0),
		NextID:   1,
		filePath: filePath,
	}

	// Try to load existing tasks from file
	tm.LoadTasks()
	return tm
}

// AddTask creates a new task and adds it to the list
func (tm *TaskManager) AddTask(title string) error {
	if title == "" {
		return fmt.Errorf("task title cannot be empty")
	}

	// Create new task with auto-incremented ID
	task := Task{
		ID:        tm.NextID,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}

	// Add to tasks slice and increment ID counter
	tm.Tasks = append(tm.Tasks, task)
	tm.NextID++

	// Save to file immediately
	return tm.SaveTasks()
}

// ListTasks returns all tasks in a formatted string
func (tm *TaskManager) ListTasks() string {
	if len(tm.Tasks) == 0 {
		return "No tasks found. Add some tasks to get started!"
	}

	// Create a formatted table header
	result := fmt.Sprintf("%-4s %-8s %-50s %-20s\n", "ID", "Status", "Title", "Created")
	result += fmt.Sprintf("%-4s %-8s %-50s %-20s\n", "----", "--------", "--------------------------------------------------", "--------------------")

	// Add each task as a formatted row
	for _, task := range tm.Tasks {
		status := "Pending"
		if task.Completed {
			status = "Done"
		}

		// Truncate title if too long for display
		displayTitle := task.Title
		if len(displayTitle) > 48 {
			displayTitle = displayTitle[:45] + "..."
		}

		result += fmt.Sprintf("%-4d %-8s %-50s %-20s\n",
			task.ID,
			status,
			displayTitle,
			task.CreatedAt.Format("2006-01-02 15:04"))
	}

	return result
}

// MarkTaskDone marks a task as completed by its ID
func (tm *TaskManager) MarkTaskDone(id int) error {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			tm.Tasks[i].Completed = true
			return tm.SaveTasks()
		}
	}
	return fmt.Errorf("task with ID %d not found", id)
}

// DeleteTask removes a task by its ID
func (tm *TaskManager) DeleteTask(id int) error {
	for i, task := range tm.Tasks {
		if task.ID == id {
			// Remove task by slicing around it
			tm.Tasks = append(tm.Tasks[:i], tm.Tasks[i+1:]...)
			return tm.SaveTasks()
		}
	}
	return fmt.Errorf("task with ID %d not found", id)
}

// GetTasks returns the current tasks slice (useful for GUI)
func (tm *TaskManager) GetTasks() []Task {
	return tm.Tasks
}

// SaveTasks writes all tasks to the JSON file
func (tm *TaskManager) SaveTasks() error {
	// Create the data structure to save
	data := struct {
		Tasks  []Task `json:"tasks"`
		NextID int    `json:"next_id"`
	}{
		Tasks:  tm.Tasks,
		NextID: tm.NextID,
	}

	// Marshal to JSON with nice formatting
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}

	// Write to file
	err = os.WriteFile(tm.filePath, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write tasks file: %w", err)
	}

	return nil
}

// LoadTasks reads tasks from the JSON file
func (tm *TaskManager) LoadTasks() error {
	// Check if file exists
	if _, err := os.Stat(tm.filePath); os.IsNotExist(err) {
		// File doesn't exist, start with empty task list
		return nil
	}

	// Read file contents
	jsonData, err := os.ReadFile(tm.filePath)
	if err != nil {
		return fmt.Errorf("failed to read tasks file: %w", err)
	}

	// Unmarshal JSON data
	var data struct {
		Tasks  []Task `json:"tasks"`
		NextID int    `json:"next_id"`
	}

	if err := json.Unmarshal(jsonData, &data); err != nil {
		return fmt.Errorf("failed to unmarshal tasks: %w", err)
	}

	// Update task manager with loaded data
	tm.Tasks = data.Tasks
	if data.NextID > 0 {
		tm.NextID = data.NextID
	}

	return nil
}
