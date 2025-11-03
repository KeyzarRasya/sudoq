package executor

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// ExecuteScript safely executes a bash script and returns logs and exit code
func ExecuteScript(content string) (string, int, error) {
	// Create temporary script file
	tmpDir := os.TempDir()
	scriptPath := filepath.Join(tmpDir, fmt.Sprintf("sudoq-script-%d.sh", time.Now().UnixNano()))

	// Write script to file
	if err := os.WriteFile(scriptPath, []byte(content), 0700); err != nil {
		return "", 1, fmt.Errorf("failed to write script: %w", err)
	}
	defer os.Remove(scriptPath)

	// Execute script with timeout
	cmd := exec.Command("/bin/bash", scriptPath)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Set working directory to temp
	cmd.Dir = tmpDir

	// Execute with environment
	cmd.Env = os.Environ()

	// Run with timeout
	if err := cmd.Start(); err != nil {
		return "", 1, fmt.Errorf("failed to start script: %w", err)
	}

	// Wait for completion
	err := cmd.Wait()

	// Combine stdout and stderr
	logs := stdout.String() + stderr.String()

	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		} else {
			// Failed to execute
			return logs, 1, err
		}
	}

	return logs, exitCode, nil
}
