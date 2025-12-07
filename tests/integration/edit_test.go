package integration

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// setupIntegrationTestEnvironment and buildBinary are reused from add_list_test.go

func TestEditCommand(t *testing.T) {
	tmpDir, binaryPath, cleanup := setupIntegrationTestEnvironment(t)
	defer cleanup()

	// Add a task first
	cmdAdd := exec.Command(binaryPath, "add", "Original task description")
	if err := cmdAdd.Run(); err != nil {
		t.Fatalf("Failed to add initial task: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // Give time for file write

	// Edit the task
	cmdEdit := exec.Command(binaryPath, "edit", "1", "Updated task description")
	var stdoutEdit bytes.Buffer
	cmdEdit.Stdout = &stdoutEdit
	cmdEdit.Stderr = os.Stderr

	if err := cmdEdit.Run(); err != nil {
		t.Fatalf("Edit command failed: %v\nStdout: %s", err, stdoutEdit.String())
	}

	expectedEditOutput := "✅ Got it. Task 1 has been updated."
	if !strings.Contains(stdoutEdit.String(), expectedEditOutput) {
		t.Errorf("Edit command output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedEditOutput, stdoutEdit.String())
	}
	time.Sleep(100 * time.Millisecond) // Give time for file write

	// Verify the update with list command
	cmdList := exec.Command(binaryPath, "list")
	var stdoutList bytes.Buffer
	cmdList.Stdout = &stdoutList
	cmdList.Stderr = os.Stderr

	if err := cmdList.Run(); err != nil {
		t.Fatalf("List command failed after edit: %v", err)
	}

	expectedListOutput := "Here's your to-do list:\n[1] Updated task description (pending)\n"
	if stdoutList.String() != expectedListOutput {
		t.Errorf("List command output mismatch after edit.\nExpected:\n\"%s\"Got:\n\"%s\"", expectedListOutput, stdoutList.String())
	}

	// Test edit on non-existent ID
	cmdEditNonExistent := exec.Command(binaryPath, "edit", "99", "Non-existent task")
	var stderrNonExistent bytes.Buffer
	cmdEditNonExistent.Stderr = &stderrNonExistent
	if err := cmdEditNonExistent.Run(); err == nil {
		t.Fatal("Expected 'edit 99' to fail, but it succeeded")
	}

	expectedErrorOutput := "Oops! I couldn't find a task with the ID 99."
	if !strings.Contains(stderrNonExistent.String(), expectedErrorOutput) {
		t.Errorf("Non-existent task error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedErrorOutput, stderrNonExistent.String())
	}

	// Test edit with invalid ID format
	cmdEditInvalidID := exec.Command(binaryPath, "edit", "abc", "Invalid ID description")
	var stderrInvalidID bytes.Buffer
	cmdEditInvalidID.Stderr = &stderrInvalidID
	if err := cmdEditInvalidID.Run(); err == nil {
		t.Fatal("Expected 'edit abc' to fail, but it succeeded")
	}
	expectedInvalidIDError := "Error: Invalid task ID. Please provide a number."
	if !strings.Contains(stderrInvalidID.String(), expectedInvalidIDError) {
		t.Errorf("Invalid ID error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedInvalidIDError, stderrInvalidID.String())
	}

	// Test edit with empty description
	cmdEditEmptyDesc := exec.Command(binaryPath, "edit", "1", "")
	var stderrEmptyDesc bytes.Buffer
	cmdEditEmptyDesc.Stderr = &stderrEmptyDesc
	if err := cmdEditEmptyDesc.Run(); err == nil {
		t.Fatal("Expected 'edit 1 ""' to fail, but it succeeded")
	}
	expectedEmptyDescError := "Error: New task description cannot be empty."
	if !strings.Contains(stderrEmptyDesc.String(), expectedEmptyDescError) {
		t.Errorf("Empty description error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedEmptyDescError, stderrEmptyDesc.String())
	}
}
