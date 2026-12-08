package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func saveTasks(tasks []task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding tasks: %w", err)
	}

	err = os.WriteFile(dataFile, data, 0644)
	if err != nil {
		return fmt.Errorf("writing %s: %w", dataFile, err)
	}

	return nil
}
