package integration

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// setupIntegrationTestEnvironment and buildBinary are reused from add_list_test.go

func TestRmCommand(t *testing.T) {
	tmpDir, binaryPath, cleanup := setupIntegrationTestEnvironment(t)
	defer cleanup()

	// Add a task first
	cmdAdd := exec.Command(binaryPath, "add", "Task to remove")
	if err := cmdAdd.Run(); err != nil {
		t.Fatalf("Failed to add initial task: %v", err)
	}
	time.Sleep(100 * time.Millisecond) // Give time for file write

	// Test successful removal with confirmation
	cmdRm := exec.Command(binaryPath, "rm", "1")
	var stdoutRm, stderrRm bytes.Buffer
	cmdRm.Stdout = &stdoutRm
	cmdRm.Stderr = &stderrRm

	// Simulate 'y' input for confirmation
	cmdRm.Stdin = strings.NewReader("y\n")

	if err := cmdRm.Run(); err != nil {
		t.Fatalf("Rm command failed: %v\nStdout: %s\nStderr: %s", err, stdoutRm.String(), stderrRm.String())
	}

	expectedConfirmPrompt := "Are you sure you want to delete \"Task to remove\"? (y/N) "
	expectedRmOutput := "✅ Okay, I've removed that task from your list."

	if !strings.Contains(stdoutRm.String(), expectedConfirmPrompt) || !strings.Contains(stdoutRm.String(), expectedRmOutput) {
		t.Errorf("Rm command output mismatch.\nExpected prompt: \"%s\"\nExpected output: \"%s\"\nGot: \"%s\"", expectedConfirmPrompt, expectedRmOutput, stdoutRm.String())
	}
	time.Sleep(100 * time.Millisecond) // Give time for file write

	// Verify the task is gone using list command
	cmdList := exec.Command(binaryPath, "list")
	var stdoutList bytes.Buffer
	cmdList.Stdout = &stdoutList
	cmdList.Stderr = os.Stderr

	if err := cmdList.Run(); err != nil {
		t.Fatalf("List command failed after rm: %v", err)
	}

	expectedListOutput := "Your to-do list is empty. Great job, or time to add a new task!\n"
	if stdoutList.String() != expectedListOutput {
		t.Errorf("List command output mismatch after rm.\nExpected:\n\"%s\"Got:\n\"%s\"", expectedListOutput, stdoutList.String())
	}

	// Add another task for testing cancellation
	cmdAdd2 := exec.Command(binaryPath, "add", "Another task to remove")
	if err := cmdAdd2.Run(); err != nil {
		t.Fatalf("Failed to add second task: %v", err)
	}
	time.Sleep(100 * time.Millisecond)

	// Test cancellation of removal
	cmdRmCancel := exec.Command(binaryPath, "rm", "2")
	var stdoutRmCancel, stderrRmCancel bytes.Buffer
	cmdRmCancel.Stdout = &stdoutRmCancel
	cmdRmCancel.Stderr = &stderrRmCancel

	// Simulate 'n' input for cancellation
	cmdRmCancel.Stdin = strings.NewReader("n\n")

	if err := cmdRmCancel.Run(); err != nil { // rm command with 'n' should exit with 0, so no error here
		t.Fatalf("Rm command with cancellation failed unexpectedly: %v\nStdout: %s\nStderr: %s", err, stdoutRmCancel.String(), stderrRmCancel.String())
	}

	expectedCancelPrompt := "Are you sure you want to delete \"Another task to remove\"? (y/N) "
	expectedCancelOutput := "Deletion cancelled."
	if !strings.Contains(stdoutRmCancel.String(), expectedCancelPrompt) || !strings.Contains(stdoutRmCancel.String(), expectedCancelOutput) {
		t.Errorf("Rm command cancellation output mismatch.\nExpected prompt: \"%s\"\nExpected output: \"%s\"\nGot: \"%s\"", expectedCancelPrompt, expectedCancelOutput, stdoutRmCancel.String())
	}
	time.Sleep(100 * time.Millisecond)

	// Verify the task is NOT gone after cancellation
	cmdList2 := exec.Command(binaryPath, "list")
	var stdoutList2 bytes.Buffer
	cmdList2.Stdout = &stdoutList2
	cmdList2.Stderr = os.Stderr

	if err := cmdList2.Run(); err != nil {
		t.Fatalf("List command failed after cancelled rm: %v", err)
	}

	expectedListOutput2 := "Here's your to-do list:\n[2] Another task to remove (pending)\n"
	if stdoutList2.String() != expectedListOutput2 {
		t.Errorf("List command output mismatch after cancelled rm.\nExpected:\n\"%s\"Got:\n\"%s\"", expectedListOutput2, stdoutList2.String())
	}

	// Test rm on non-existent ID
	cmdRmNonExistent := exec.Command(binaryPath, "rm", "99")
	var stderrRmNonExistent bytes.Buffer
	cmdRmNonExistent.Stderr = &stderrRmNonExistent
	if err := cmdRmNonExistent.Run(); err == nil {
		t.Fatal("Expected 'rm 99' to fail, but it succeeded")
	}

	expectedErrorOutput := "Oops! I couldn't find a task with the ID 99."
	if !strings.Contains(stderrRmNonExistent.String(), expectedErrorOutput) {
		t.Errorf("Non-existent task error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedErrorOutput, stderrRmNonExistent.String())
	}

	// Test rm with invalid ID format
	cmdRmInvalidID := exec.Command(binaryPath, "rm", "abc")
	var stderrRmInvalidID bytes.Buffer
	cmdRmInvalidID.Stderr = &stderrRmInvalidID
	if err := cmdRmInvalidID.Run(); err == nil {
		t.Fatal("Expected 'rm abc' to fail, but it succeeded")
	}
	expectedInvalidIDError := "Error: Invalid task ID. Please provide a number."
	if !strings.Contains(stderrRmInvalidID.String(), expectedInvalidIDError) {
		t.Errorf("Invalid ID error output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedInvalidIDError, stderrRmInvalidID.String())
	}
}
