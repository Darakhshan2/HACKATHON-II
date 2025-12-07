package integration

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	binaryName = "todo"
)

// buildBinary builds the todo CLI application and returns the path to the executable.
func buildBinary(t *testing.T, tmpDir string) string {
	cmd := exec.Command("go", "build", "-o", filepath.Join(tmpDir, binaryName), "../../cmd/todo")
	cmd.Stderr = os.Stderr // Pipe stderr to catch build errors

	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build %s binary: %v", binaryName, err)
	}
	return filepath.Join(tmpDir, binaryName)
}

// setupIntegrationTestEnvironment creates a temporary directory and builds the binary.
func setupIntegrationTestEnvironment(t *testing.T) (string, string, func()) {
	tmpDir, err := ioutil.TempDir("", "todo-integration-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}

	// Build the binary into the temp directory
	binaryPath := buildBinary(t, tmpDir)

	// Ensure a clean .todo directory in the temp home for each test
	testHomeDir := filepath.Join(tmpDir, "test_home")
	err = os.MkdirAll(testHomeDir, 0755)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create test home directory: %v", err)
	}

	// Override os.UserHomeDir for testing purposes
	originalUserHomeDir := os.Getenv("HOME")
	if originalUserHomeDir == "" {
		originalUserHomeDir = os.Getenv("USERPROFILE")
	}
	os.Setenv("HOME", testHomeDir)
	os.Setenv("USERPROFILE", testHomeDir)

	cleanup := func() {
		os.RemoveAll(tmpDir)
		os.Setenv("HOME", originalUserHomeDir)
		os.Setenv("USERPROFILE", originalUserHomeDir)
	}

	return tmpDir, binaryPath, cleanup
}

func TestAddAndListCommands(t *testing.T) {
	tmpDir, binaryPath, cleanup := setupIntegrationTestEnvironment(t)
	defer cleanup()

	// Test adding a task
	cmdAdd := exec.Command(binaryPath, "add", "Buy groceries")
	var stdoutAdd, stderrAdd bytes.Buffer
	cmdAdd.Stdout = &stdoutAdd
	cmdAdd.Stderr = &stderrAdd

	if err := cmdAdd.Run(); err != nil {
		t.Fatalf("Add command failed: %v\nStdout: %s\nStderr: %s", err, stdoutAdd.String(), stderrAdd.String())
	}

	expectedAddOutput := "✅ Great! I've added \"Buy groceries\" to your list."
	if !strings.Contains(stdoutAdd.String(), expectedAddOutput) {
		t.Errorf("Add command output mismatch.\nExpected to contain: \"%s\"\nGot: \"%s\"", expectedAddOutput, stdoutAdd.String())
	}

	// Give a small delay to ensure file system writes are complete (especially on slower systems)
	time.Sleep(100 * time.Millisecond)

	// Test listing tasks
	cmdList := exec.Command(binaryPath, "list")
	var stdoutList, stderrList bytes.Buffer
	cmdList.Stdout = &stdoutList
	cmdList.Stderr = &stderrList

	if err := cmdList.Run(); err != nil {
		t.Fatalf("List command failed: %v\nStdout: %s\nStderr: %s", err, stdoutList.String(), stderrList.String())
	}

	expectedListOutput := "Here's your to-do list:\n[1] Buy groceries (pending)\n"
	if stdoutList.String() != expectedListOutput {
		t.Errorf("List command output mismatch.\nExpected:\n\"%s\"Got:\n\"%s\"", expectedListOutput, stdoutList.String())
	}

	// Test adding another task and listing again
	cmdAdd2 := exec.Command(binaryPath, "add", "Walk the dog")
	if err := cmdAdd2.Run(); err != nil {
		t.Fatalf("Second add command failed: %v", err)
	}
	time.Sleep(100 * time.Millisecond)

	cmdList2 := exec.Command(binaryPath, "list")
	var stdoutList2 bytes.Buffer
	cmdList2.Stdout = &stdoutList2
	if err := cmdList2.Run(); err != nil {
		t.Fatalf("Second list command failed: %v", err)
	}

	expectedListOutput2 := "Here's your to-do list:\n[1] Buy groceries (pending)\n[2] Walk the dog (pending)\n"
	if stdoutList2.String() != expectedListOutput2 {
		t.Errorf("Second list command output mismatch.\nExpected:\n\"%s\"Got:\n\"%s\"", expectedListOutput2, stdoutList2.String())
	}
}
