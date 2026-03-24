package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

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
	case "update":
		handleUpdate()
	case "mark-in-progress":
		handleMark(models.StatusInProgress)
	case "mark-done":
		handleMark(models.StatusDone)
	case "mark-pending":
		handleMark(models.StatusPending)
	case "mark-skipped":
		handleMark(models.StatusSkipped)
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

	id := getNextID(tasks)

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
	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasts:", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}

	var filter string
	if len(os.Args) >= 3 {
		filter = strings.Join(os.Args[2:], " ")
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	fmt.Printf("%-3s | %-20s | %-10s\n", "ID", "Description", "Status")
	fmt.Println("------------------------------------")
	for _, task := range tasks {
		if filter != "" && task.Status != filter {
			continue
		}

		fmt.Printf("%-3d | %-20s | %-10s\n", task.ID, task.Description, task.Status)
	}
}

func handleDelete() {
	if len(os.Args) < 3 {
		fmt.Println("Please provide task ID")
		return
	}

	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	found := false
	var updatedTasks []models.Task

	for _, task := range tasks {
		if task.ID == id {
			found = true
			continue
		}
		updatedTasks = append(updatedTasks, task)
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	err = storage.SaveTask(updatedTasks)
	if err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}

	fmt.Println("Task deleted:", id)
}

func handleUpdate() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: task-cli update <id> \"new description\"")
		return
	}

	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	newDescription := os.Args[3]

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	found := false

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Description = newDescription
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	err = storage.SaveTask(tasks)
	if err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}

	fmt.Println("Task updated:", id)
}

func handleMark(status string) {
	if len(os.Args) < 3 {
		fmt.Println("Please provide task ID")
		return
	}

	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	found := false

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Status = status
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	err = storage.SaveTask(tasks)
	if err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}

	fmt.Printf("Task %d marked as %s\n", id, status)
}

func getNextID(tasks []models.Task) int {
	maxID := 0

	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}

	return maxID + 1
}
