package main

import (
	"fmt"
	"os"

	"github.com/nainghtetlinn/go-cli-task-tracker/models"
	"github.com/nainghtetlinn/go-cli-task-tracker/storage"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: task-cli <command> [arguments]")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		handleAdd()
	case "list":
		handleList()
	case "delete":
		handleDelete()
	default:
		fmt.Println("Unknown command:", command)
	}

}

func handleAdd() {
	if len(os.Args) < 3 {
		fmt.Println("Please provide a task description")
		return
	}

	description := os.Args[2]

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasts:", err)
		return
	}

	id := len(tasks) + 1

	task := models.Task{
		ID:          id,
		Description: description,
		Status:      models.StatusPending,
	}

	tasks = append(tasks, task)

	err = storage.SaveTask(tasks)
	if err != nil {
		fmt.Println("Error saving task:", err)
		return
	}

	fmt.Println("Task added:", description)
}

func handleList() {
	fmt.Println("List command triggered")
}

func handleDelete() {
	fmt.Println("Delete command triggered")
}
