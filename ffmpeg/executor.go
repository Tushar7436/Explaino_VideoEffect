package ffmpeg

import (
	"bytes"
	"fmt"
	"os/exec"
)

// ExecuteResult holds the result of FFmpeg execution
type ExecuteResult struct {
	Success bool
	Stdout  string
	Stderr  string
	Error   error
}

// Execute runs the FFmpeg command
func Execute(args []string) ExecuteResult {
	cmd := exec.Command("ffmpeg", args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := ExecuteResult{
		Success: err == nil,
		Stdout:  stdout.String(),
		Stderr:  stderr.String(),
		Error:   err,
	}

	return result
}

// FormatError formats the FFmpeg error for user-friendly output
func FormatError(result ExecuteResult) string {
	if result.Error != nil {
		return fmt.Sprintf("FFmpeg execution failed: %v\nStderr: %s", result.Error, result.Stderr)
	}
	return "Unknown error"
}
