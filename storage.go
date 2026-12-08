package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const dataFile = "tasks.json"

func loadTasks() ([]task, error) {
	data, err := os.ReadFile(dataFile)
	if errors.Is(err, os.ErrNotExist) {
		return []task{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dataFile, err)
	}

	if len(data) == 0 {
		return []task{}, nil
	}

	var tasks []task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", dataFile, err)
	}
	return tasks, nil

}
