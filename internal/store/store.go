package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort" // Added sort import

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/models"
)

const (
	dataFileName = "tasks.json"
)

// Store provides methods for loading and saving tasks.
type Store struct {
	filePath string
}

// NewStore creates a new Store instance.
func NewStore() (*Store, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("could not find user home directory: %w", err)
	}

	dataDir := filepath.Join(homeDir, ".todo")
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		err = os.MkdirAll(dataDir, 0755)
		if err != nil {
			return nil, fmt.Errorf("could not create data directory %s: %w", dataDir, err)
		}
	}

	return &Store{
		filePath: filepath.Join(dataDir, dataFileName),
	}, nil
}

// LoadTasks loads tasks from the JSON file.
func (s *Store) LoadTasks() ([]models.Task, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Task{}, nil // Return empty list if file does not exist
		}
		return nil, fmt.Errorf("could not read tasks file: %w", err)
	}

	var tasks []models.Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, fmt.Errorf("could not unmarshal tasks: %w", err)
	}

	return tasks, nil
}

// SaveTasks saves tasks to the JSON file.
func (s *Store) SaveTasks(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal tasks: %w", err)
	}

	err = os.WriteFile(s.filePath, data, 0644)
	if err != nil {
		return fmt.Errorf("could not write tasks file: %w", err)
	}

	return nil
}

// GetNextID generates the next available ID for a new task.
func (s *Store) GetNextID(tasks []models.Task) int {
	if len(tasks) == 0 {
		return 1
	}

	// Make a copy to avoid modifying the original slice order
	tasksCopy := make([]models.Task, len(tasks))
	copy(tasksCopy, tasks)

	// Sort tasks by ID in descending order to find the maximum ID
	sort.Slice(tasksCopy, func(i, j int) bool {
		return tasksCopy[i].ID > tasksCopy[j].ID
	})

	return tasksCopy[0].ID + 1
}