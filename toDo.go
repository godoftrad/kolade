package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Get the file path where tasks are stored and assign it to taskFile
var taskFile = getTaskFilePath()

// task stores the list of tasks
var task []Task

// Task represents a to-do item with a name and completion status
type Task struct {
	Name string
	Done bool
}

func saveTasks() {
	// Create (or overwrite) the file at the path stored in taskFile
	file, err := os.Create(taskFile)
	if err != nil {
		fmt.Println("Error saving tasks:", err)
		return // Exit if file couldn't be created
	}
	defer file.Close() // Ensure the file is closed when function ends

	// Create a JSON encoder and write (encode) the tasks into the file
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(task); err != nil {
		fmt.Println("Error encoding tasks:", err)
	}
}

func getTaskFilePath() string {
	homeDir, err := os.UserHomeDir() // Get current user's home directory
	if err != nil {
		fmt.Println("Error finding home directory:", err)
		return "tasks.json" // If error, use a file in the current directory
	}
	// Return path like /Users/Kolade/tasks.json or C:\Users\Kolade\tasks.json
	return filepath.Join(homeDir, "tasks.json")
}

// loadTasks reads tasks from the file into the task slice
func loadTasks() {
	// Open the file for reading
	file, err := os.Open(taskFile)
	if err != nil {
		// If file doesn't exist start with empty tasks list
		return
	}
	defer file.Close()

	// Decode JSON from file back into the task slice
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&task); err != nil {
		fmt.Println("Error decoding tasks:", err)
	}
}

// addTask prompts the user to enter a task name and adds it to the task list
func addTask() {
	var name string
	fmt.Println("Enter Task name: ")
	fmt.Scanln(&name)

	// Append a new task with Done defaulting to false
	task = append(task, Task{Name: name})
	fmt.Println("Task added")
}

// viewTask displays all tasks with their status (Pending or Done)
func viewTask() {
	if len(task) == 0 {
		fmt.Println("No task found")
		return
	}

	fmt.Println("Your tasks:")
	for i, t := range task {
		status := "Pending"
		if t.Done {
			status = "Done"
		}
		fmt.Printf("%d. %s [%s]\n", i+1, t.Name, status)
	}
}

// markTaskDone lets the user select a task by number and mark it as done
func markTaskDone() {
	if len(task) == 0 {
		fmt.Println("No task to mark")
		return
	}

	viewTask()
	var index int
	fmt.Println("Enter task number to mark as done: ")
	fmt.Scanln(&index)

	// Validate the task number
	if index < 1 || index > len(task) {
		fmt.Println("Invalid task number")
		return
	}

	task[index-1].Done = true
	fmt.Println("Marked task as done!")
}

// deleteTask lets the user delete a task by number
func deleteTask() {
	if len(task) == 0 {
		fmt.Println("No task to delete")
		return
	}

	viewTask()
	var index int
	fmt.Println("Enter task number to delete: ")
	fmt.Scanln(&index)

	if index < 1 || index > len(task) {
		fmt.Println("Invalid task number")
		return
	}

	// Remove the selected task by slicing
	task = append(task[:index-1], task[index:]...)
	fmt.Println("Task deleted")
}

// main function runs the CLI menu
func main() {
	loadTasks()
	for {
		fmt.Println("=== Welcome to Kolade's TODO system ===")
		fmt.Println("1. Add Task")
		fmt.Println("2. View Task")
		fmt.Println("3. Mark Task as Done")
		fmt.Println("4. Delete Task")
		fmt.Println("5. Exit")

		var choice int
		fmt.Println("Enter your choice: ")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			addTask()
		case 2:
			viewTask()
		case 3:
			markTaskDone()
		case 4:
			deleteTask()
		case 5:
			fmt.Println("Exit, bye!")
			return
		default:
			fmt.Println("Invalid Choice")
		}
	}
}
