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

// setupTestEnvironment is reused from other test files.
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

func TestEditCommand_Success(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	s, err := store.NewStore()
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	// Add an initial task
	tasks := []models.Task{
		{ID: 1, Description: "Original Task Description", Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	err = s.SaveTasks(tasks)
	if err != nil {
		t.Fatalf("Failed to save tasks: %v", err)
	}

	// Redirect stdout to capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Execute the edit command
	editCmd.Run(editCmd, []string{"1", "Updated Task Description"})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stdout = oldStdout // Restore stdout

	expectedOutput := "✅ Got it. Task 1 has been updated.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Expected output to contain \"%s\", got \"%s\"", expectedOutput, string(out))
	}

	// Verify the task description was updated in the file
	updatedTasks, err := s.LoadTasks()
	if err != nil {
		t.Fatalf("Failed to load tasks after edit: %v", err)
	}
	if len(updatedTasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(updatedTasks))
	}
	if updatedTasks[0].Description != "Updated Task Description" {
		t.Errorf("Expected task description \"Updated Task Description\", got \"%s\"", updatedTasks[0].Description)
	}
	if updatedTasks[0].UpdatedAt.Equal(tasks[0].CreatedAt) {
		t.Errorf("Expected UpdatedAt to be updated, but it's still %v", updatedTasks[0].UpdatedAt)
	}
}

func TestEditCommand_TaskNotFound(t *testing.T) {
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

	// Execute the edit command for a non-existent task
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
		} else {
			t.Fatal("Expected os.Exit to be called, but it wasn't")
		}
	}()

	editCmd.Run(editCmd, []string{"99", "New Description"})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stderr = oldStderr // Restore stderr

	expectedOutput := "Oops! I couldn't find a task with the ID 99.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Non-existent task error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedOutput, string(out))
	}
}

func TestEditCommand_InvalidID(t *testing.T) {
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

	// Execute the edit command with invalid ID
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
		} else {
			t.Fatal("Expected os.Exit to be called, but it wasn't")
		}
	}()

	editCmd.Run(editCmd, []string{"abc", "New Description"})

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stderr = oldStderr // Restore stderr

	expectedOutput := "Error: Invalid task ID. Please provide a number.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Invalid ID error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedOutput, string(out))
	}
}

func TestEditCommand_EmptyDescription(t *testing.T) {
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

	// Execute the edit command with empty new description
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
		} else {
			t.Fatal("Expected os.Exit to be called, but it wasn't")
		}
	}()

	editCmd.Run(editCmd, []string{"1", ""}) // Task ID and empty description

	w.Close()
	out, _ := ioutil.ReadAll(r)
	os.Stderr = oldStderr // Restore stderr

	expectedOutput := "Error: New task description cannot be empty.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Empty description error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedOutput, string(out))
	}
}

// osExit is a variable that can be reassigned for testing purposes.
var osExit = os.Exit
