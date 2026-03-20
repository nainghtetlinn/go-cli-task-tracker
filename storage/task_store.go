package storage

import (
	"encoding/json"
	"os"

	"github.com/nainghtetlinn/go-cli-task-tracker/models"
)

const FileName = "tasks.json"

func LoadTasks() ([]models.Task, error) {
	if _, err := os.Stat(FileName); err != nil {
		return []models.Task{}, nil
	}

	data, err := os.ReadFile(FileName)
	if err != nil {
		return nil, err
	}

	var tasks []models.Task

	if len(data) == 0 {
		return []models.Task{}, nil
	}

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func SaveTask(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return nil
	}

	return os.WriteFile(FileName, data, 0644)
}
