package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/models"
	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/store"
)

// setupTestEnvironment is reused from add_test.go and list_test.go
// It sets up a temporary directory for test files and returns its path and a cleanup function.
// It also overrides os.UserHomeDir for testing purposes.
func setupTestEnvironment(t *testing.T) (string, func()) {
	tmpDir, err := ioutil.TempDir("", "todo-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}

	originalUserHomeDir := os.Getenv("HOME")
	if originalUserHomeDir == "" {
		originalUserHomeDir = os.Getenv("USERPROFILE")
	}
	os.Setenv("HOME", tmpDir)
	os.Setenv("USERPROFILE", tmpDir)

	cleanup := func() {
		os.RemoveAll(tmpDir)
		os.Setenv("HOME", originalUserHomeDir)
		os.Setenv("USERPROFILE", originalUserHomeDir)
	}
	return tmpDir, cleanup
}

func TestDoneCommand_Success(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	s, err := store.NewStore()
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	// Add a pending task
	tasks := []models.Task{
		{ID: 1, Description: "Pending Task", Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	err = s.SaveTasks(tasks)
	if err != nil {
		t.Fatalf("Failed to save tasks: %v", err)
	}

	// Redirect stdout to capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute the done command
	doneCmd.Run(doneCmd, []string{"1"})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stdout = oldStdout // Restore stdout

	expectedOutput := "✅ Excellent! I\'ve marked task 1 as complete. Keep it up!\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Expected output to contain \"%s\", got \"%s\"", expectedOutput, string(out))
	}

	// Verify the task status was updated in the file
	updatedTasks, err := s.LoadTasks()
	if err != nil {
		t.Fatalf("Failed to load tasks after done: %v", err)
	}
	if len(updatedTasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(updatedTasks))
	}
	if updatedTasks[0].Status != "completed" {
		t.Errorf("Expected task status \"completed\", got \"%s\"", updatedTasks[0].Status)
	}
}

func TestDoneCommand_TaskNotFound(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Redirect stderr to capture output
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// Mock os.Exit
	originalOsExit := osExit
	defer func() { osExit = originalOsExit }()
	exitCalled := false
	osExit = func(code int) {
		exitCalled = true
		panic(fmt.Sprintf("os.Exit called with code %d", code)) // Use panic to stop execution and allow recovery
	}

	// Execute the done command for a non-existent task
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
		} else {
			t.Fatal("Expected os.Exit to be called, but it wasn\'t")
		}
	}()

	doneCmd.Run(doneCmd, []string{"99"})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stderr = oldStderr // Restore stderr

	expectedOutput := "Oops! I couldn\'t find a task with the ID 99.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Expected stderr output to contain \"%s\", got \"%s\"", expectedOutput, string(out))
	}
}

func TestDoneCommand_InvalidID(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Redirect stderr to capture output
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// Mock os.Exit
	originalOsExit := osExit
	defer func() { osExit = originalOsExit }()
	exitCalled := false
	osExit = func(code int) {
		exitCalled = true
		panic(fmt.Sprintf("os.Exit called with code %d", code))
	}

	// Execute the done command with invalid ID
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
			// If os.Exit is called, we consider it a successful test of this error path.
		} else {
			t.Fatal("Expected os.Exit to be called, but it wasn\'t")
		}
	}()

	doneCmd.Run(doneCmd, []string{"abc"})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stderr = oldStderr // Restore stderr

	expectedOutput := "Error: Invalid task ID. Please provide a number.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Expected stderr output to contain \"%s\", got \"%s\"", expectedOutput, string(out))
	}
}

// osExit is a variable that can be reassigned for testing purposes.
var osExit = os.Exit
