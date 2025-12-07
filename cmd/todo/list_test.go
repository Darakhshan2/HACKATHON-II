package main

import (
	"bytes"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/models"
	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/store"
)

// setupTestEnvironment creates a temporary directory for test files and returns its path.
func setupTestEnvironment(t *testing.T) (string, func()) {
	tmpDir, err := ioutil.TempDir("", "todo-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}

	// Override os.UserHomeDir for testing purposes
	originalUserHomeDir := os.Getenv("HOME") // For Unix/macOS
	if originalUserHomeDir == "" {
		originalUserHomeDir = os.Getenv("USERPROFILE") // For Windows
	}
	os.Setenv("HOME", tmpDir)
	os.Setenv("USERPROFILE", tmpDir) // Ensure both are set for cross-platform consistency

	return tmpDir, func() {
		os.RemoveAll(tmpDir)
		os.Setenv("HOME", originalUserHomeDir)
		os.Setenv("USERPROFILE", originalUserHomeDir)
	}
}

func TestListCommand_EmptyList(t *testing.T) {
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Redirect stdout to capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	listCmd.Run(listCmd, []string{})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stdout = oldStdout // Restore stdout

	expectedOutput := "Your to-do list is empty. Great job, or time to add a new task!\n"
	if string(out) != expectedOutput {
		t.Errorf("Expected output \"%s\", got \"%s\"", expectedOutput, string(out))
	}
}

func TestListCommand_WithTasks(t *testing.T) {
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	s, err := store.NewStore()
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	// Create some dummy tasks
	tasks := []models.Task{
		{ID: 1, Description: "Task One", Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: 2, Description: "Task Two", Status: "completed", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: 3, Description: "Task Three", Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	err = s.SaveTasks(tasks)
	if err != nil {
		t.Fatalf("Failed to save tasks: %v", err)
	}

	// Redirect stdout to capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	listCmd.Run(listCmd, []string{})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stdout = oldStdout // Restore stdout

	expectedOutput := "Here\'s your to-do list:\n[1] Task One (pending)\n[2] Task Two (completed)\n[3] Task Three (pending)\n"
	if string(out) != expectedOutput {
		t.Errorf("Expected output:\n\"%s\"Got:\n\"%s\"", expectedOutput, string(out))
	}
}
