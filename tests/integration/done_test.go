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

func TestDoneCommand(t *testing.T) {
	tmpDir, binaryPath, cleanup := setupIntegrationTestEnvironment(t)
	defer cleanup()

	// Add a task first
	cmdAdd := exec.Command(binaryPath, "add", "Task to be done")
	if err := cmdAdd.Run(); err != nil {
		t.Fatalf("Failed to add initial task: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // Give time for file write

	// Mark the task as done
	cmdDone := exec.Command(binaryPath, "done", "1")
	var stdoutDone bytes.Buffer
	cmdDone.Stdout = &stdoutDone
	cmdDone.Stderr = os.Stderr

	if err := cmdDone.Run(); err != nil {
		t.Fatalf("Done command failed: %v\nStdout: %s", err, stdoutDone.String())
	}

	expectedDoneOutput := "✅ Excellent! I've marked task 1 as complete. Keep it up!"
	if !strings.Contains(stdoutDone.String(), expectedDoneOutput) {
		t.Errorf("Done command output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedDoneOutput, stdoutDone.String())
	}
	time.Sleep(100 * time.Millisecond) // Give time for file write

	// Verify status with list command
	cmdList := exec.Command(binaryPath, "list")
	var stdoutList bytes.Buffer
	cmdList.Stdout = &stdoutList
	cmdList.Stderr = os.Stderr

	if err := cmdList.Run(); err != nil {
		t.Fatalf("List command failed after done: %v", err)
	}

	expectedListOutput := "Here\'s your to-do list:\n[1] Task to be done (completed)\n"
	if stdoutList.String() != expectedListOutput {
		t.Errorf("List command output mismatch after done.\nExpected:\n\"%s\"Got:\n\"%s\"", expectedListOutput, stdoutList.String())
	}

	// Test done on non-existent ID
	cmdDoneNonExistent := exec.Command(binaryPath, "done", "99")
	var stderrNonExistent bytes.Buffer
	cmdDoneNonExistent.Stderr = &stderrNonExistent
	if err := cmdDoneNonExistent.Run(); err == nil {
		t.Fatal("Expected 'done 99' to fail, but it succeeded")
	}

	expectedErrorOutput := "Oops! I couldn\'t find a task with the ID 99."
	if !strings.Contains(stderrNonExistent.String(), expectedErrorOutput) {
		t.Errorf("Non-existent task error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedErrorOutput, stderrNonExistent.String())
	}

	// Test done with invalid ID format
	cmdDoneInvalidID := exec.Command(binaryPath, "done", "abc")
	var stderrInvalidID bytes.Buffer
	cmdDoneInvalidID.Stderr = &stderrInvalidID
	if err := cmdDoneInvalidID.Run(); err == nil {
		t.Fatal("Expected 'done abc' to fail, but it succeeded")
	}
	expectedInvalidIDError := "Error: Invalid task ID. Please provide a number."
	if !strings.Contains(stderrInvalidID.String(), expectedInvalidIDError) {
		t.Errorf("Invalid ID error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedInvalidIDError, stderrInvalidID.String())
	}
}
