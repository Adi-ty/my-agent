package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"

	"google.golang.org/genai"
)

// ExecuteCommandTool runs shell commands.
type ExecuteCommandTool struct{}

func (t *ExecuteCommandTool) Name() string { return "execute_command" }

func (t *ExecuteCommandTool) Description() string {
	return "Execute a shell command and return stdout, stderr, and exit code. Use this to run any CLI command, install packages, run scripts, etc."
}

func (t *ExecuteCommandTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"command": {
				Type:        genai.TypeString,
				Description: "The shell command to execute",
			},
			"working_dir": {
				Type:        genai.TypeString,
				Description: "Working directory for the command (optional, defaults to current directory)",
			},
			"timeout_seconds": {
				Type:        genai.TypeInteger,
				Description: "Timeout in seconds (optional, defaults to 30)",
			},
		},
		Required: []string{"command"},
	}
}

func (t *ExecuteCommandTool) Execute(args map[string]any) (string, error) {
	command, ok := args["command"].(string)
	if !ok || command == "" {
		return "", fmt.Errorf("command is required")
	}

	timeout := 30
	if t, ok := args["timeout_seconds"].(float64); ok {
		timeout = int(t)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", command)

	if dir, ok := args["working_dir"].(string); ok && dir != "" {
		cmd.Dir = dir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else if ctx.Err() == context.DeadlineExceeded {
			return fmt.Sprintf("Command timed out after %d seconds\nStdout: %s\nStderr: %s",
				timeout, stdout.String(), stderr.String()), nil
		} else {
			return "", fmt.Errorf("failed to run command: %w", err)
		}
	}

	result := fmt.Sprintf("Exit Code: %d\nStdout:\n%s", exitCode, stdout.String())
	if stderr.Len() > 0 {
		result += fmt.Sprintf("\nStderr:\n%s", stderr.String())
	}
	return result, nil
}
