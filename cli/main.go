package main

import (
	"fmt"
	"os"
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
	fmt.Println("Add command triggered")
}

func handleList() {
	fmt.Println("List command triggered")
}

func handleDelete() {
	fmt.Println("Delete command triggered")
}
