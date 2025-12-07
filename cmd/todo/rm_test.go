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

func TestRmCommand_Success_Confirmed(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	s, err := store.NewStore()
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	// Add a task
	tasks := []models.Task{
		{ID: 1, Description: "Task to delete", Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	err = s.SaveTasks(tasks)
	if err != nil {
		t.Fatalf("Failed to save tasks: %v", err)
	}

	// Mock stdin for confirmation
	oldStdin := os.Stdin
	rPipe, wPipe, _ := os.Pipe()
	os.Stdin = rPipe
	defer func() { os.Stdin = oldStdin }()

	// Provide "y" for confirmation
	go func() {
		_, _ = wPipe.WriteString("y\n")
		wPipe.Close()
	}()

	// Redirect stdout to capture output
	oldStdout := os.Stdout
	rOut, wOut, _ := os.Pipe()
	os.Stdout = wOut
	defer func() { os.Stdout = oldStdout }()

	// Execute the rm command
	rmCmd.Run(rmCmd, []string{"1"})

	wOut.Close()
	out, _ := ioutil.ReadAll(rOut)

	expectedOutput := "✅ Okay, I've removed that task from your list.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Expected output to contain \"%s\", got \"%s\"", expectedOutput, string(out))
	}

	// Verify the task was deleted
	updatedTasks, err := s.LoadTasks()
	if err != nil {
		t.Fatalf("Failed to load tasks after rm: %v", err)
	}
	if len(updatedTasks) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(updatedTasks))
	}
}

func TestRmCommand_Success_Cancelled(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	s, err := store.NewStore()
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	// Add a task
	tasks := []models.Task{
		{ID: 1, Description: "Task to delete", Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	err = s.SaveTasks(tasks)
	if err != nil {
		t.Fatalf("Failed to save tasks: %v", err)
	}

	// Mock stdin for confirmation
	oldStdin := os.Stdin
	rPipe, wPipe, _ := os.Pipe()
	os.Stdin = rPipe
	defer func() { os.Stdin = oldStdin }()

	// Provide "n" for cancellation
	go func() {
		_, _ = wPipe.WriteString("n\n")
		wPipe.Close()
	}()

	// Redirect stdout to capture output
	oldStdout := os.Stdout
	rOut, wOut, _ := os.Pipe()
	os.Stdout = wOut
	defer func() { os.Stdout = oldStdout }()

	// Mock os.Exit
	originalOsExit := osExit
	defer func() { osExit = originalOsExit }()
	exitCalled := false
	osExit = func(code int) {
		exitCalled = true
		if code != 0 { // Should exit with 0 for cancellation
			t.Errorf("Expected os.Exit(0) on cancellation, got %d", code)
		}
		panic(fmt.Sprintf("os.Exit called with code %d", code))
	}

	// Execute the rm command
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
		} else {
			t.Fatal("Expected os.Exit to be called for cancellation, but it wasn't")
		}
	}()

	rmCmd.Run(rmCmd, []string{"1"})

	wOut.Close()
	out, _ := ioutil.ReadAll(rOut)

	expectedPrompt := "Are you sure you want to delete \"Task to delete\"? (y/N) "
	expectedCancelOutput := "Deletion cancelled."
	if !strings.Contains(string(out), expectedPrompt) || !strings.Contains(string(out), expectedCancelOutput) {
		t.Errorf("Expected output to contain prompt and cancellation message, got \"%s\"", string(out))
	}

	// Verify the task was NOT deleted
	updatedTasks, err := s.LoadTasks()
	if err != nil {
		t.Fatalf("Failed to load tasks after rm: %v", err)
	}
	if len(updatedTasks) != 1 {
		t.Errorf("Expected 1 task (not deleted), got %d", len(updatedTasks))
	}
}

func TestRmCommand_TaskNotFound(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Redirect stderr to capture output
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()

	// Mock os.Exit
	originalOsExit := osExit
	defer func() { osExit = originalOsExit }()
	exitCalled := false
	osExit = func(code int) {
		exitCalled = true
		if code != 1 {
			t.Errorf("Expected os.Exit(1) for task not found, got %d", code)
		}
		panic(fmt.Sprintf("os.Exit called with code %d", code))
	}

	// Execute the rm command for a non-existent task
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
		} else {
			t.Fatal("Expected os.Exit to be called, but it wasn't")
		}
	}()

	rmCmd.Run(rmCmd, []string{"99"})

	w.Close()
	out, _ := ioutil.ReadAll(r)

	expectedOutput := "Oops! I couldn't find a task with the ID 99.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Non-existent task error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedOutput, string(out))
	}
}

func TestRmCommand_InvalidID(t *testing.T) {
	_, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Redirect stderr to capture output
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()

	// Mock os.Exit
	originalOsExit := osExit
	defer func() { osExit = originalOsExit }()
	exitCalled := false
	osExit = func(code int) {
		exitCalled = true
		if code != 1 {
			t.Errorf("Expected os.Exit(1) for invalid ID, got %d", code)
		}
		panic(fmt.Sprintf("os.Exit called with code %d", code))
	}

	// Execute the rm command with invalid ID
	defer func() {
		if r := recover(); r != nil {
			if !exitCalled {
				t.Fatalf("os.Exit was not called, but panic occurred: %v", r)
			}
		} else {
			t.Fatal("Expected os.Exit to be called, but it wasn't")
		}
	}()

	rmCmd.Run(rmCmd, []string{"abc"})

	w.Close()
	out, _ := ioutil.ReadAll(r)

	expectedOutput := "Error: Invalid task ID. Please provide a number.\n"
	if !strings.Contains(string(out), expectedOutput) {
		t.Errorf("Invalid ID error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedOutput, string(out))
	}
}

// osExit is a variable that can be reassigned for testing purposes, reused from add_test.go
var osExit = os.Exit
