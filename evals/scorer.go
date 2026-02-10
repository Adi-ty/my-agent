package evals

import (
	"os"
	"os/exec"
	"strings"
)

// Score evaluates an eval result against its test case criteria.
func Score(tc EvalCase, result EvalResult) (bool, string) {
	switch tc.CheckType {
	case "contains":
		return scoreContains(tc, result)
	case "tool_used":
		return scoreToolUsed(tc, result)
	case "file_exists":
		return scoreFileExists(tc, result)
	case "command_output":
		return scoreCommandOutput(tc, result)
	default:
		// Default: check if expected_output is contained in result
		if tc.ExpectedOutput != "" {
			return scoreContains(tc, result)
		}
		// If no check criteria, just check that we got some output and no error
		if result.Error != "" {
			return false, "Agent returned an error"
		}
		if result.Output == "" && len(result.ToolsUsed) == 0 {
			return false, "No output or tool usage"
		}
		return true, "Agent produced output"
	}
}

func scoreContains(tc EvalCase, result EvalResult) (bool, string) {
	expected := tc.ExpectedOutput
	if tc.CheckValue != "" {
		expected = tc.CheckValue
	}

	if strings.Contains(strings.ToLower(result.Output), strings.ToLower(expected)) {
		return true, "Output contains expected text"
	}
	return false, "Output does not contain: " + expected
}

func scoreToolUsed(tc EvalCase, result EvalResult) (bool, string) {
	toolName := tc.CheckValue
	if toolName == "" && len(tc.ExpectedToolCalls) > 0 {
		// Check all expected tool calls
		for _, expected := range tc.ExpectedToolCalls {
			found := false
			for _, used := range result.ToolsUsed {
				if used == expected {
					found = true
					break
				}
			}
			if !found {
				return false, "Expected tool not used: " + expected
			}
		}
		return true, "All expected tools were used"
	}

	for _, used := range result.ToolsUsed {
		if used == toolName {
			return true, "Tool was used: " + toolName
		}
	}
	return false, "Tool was not used: " + toolName
}

func scoreFileExists(tc EvalCase, result EvalResult) (bool, string) {
	path := tc.CheckValue
	if _, err := os.Stat(path); err == nil {
		return true, "File exists: " + path
	}
	return false, "File does not exist: " + path
}

func scoreCommandOutput(tc EvalCase, result EvalResult) (bool, string) {
	parts := strings.SplitN(tc.CheckValue, "|||", 2)
	if len(parts) != 2 {
		return false, "Invalid command_output format (use 'command|||expected')"
	}

	cmd := strings.TrimSpace(parts[0])
	expected := strings.TrimSpace(parts[1])

	output, err := exec.Command("sh", "-c", cmd).Output()
	if err != nil {
		return false, "Verification command failed: " + err.Error()
	}

	if strings.Contains(strings.ToLower(string(output)), strings.ToLower(expected)) {
		return true, "Command output matches"
	}
	return false, "Command output does not contain: " + expected
}
