package approval

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Approver defines the interface for tool call approval.
type Approver interface {
	Approve(toolName string, args map[string]any) (approved bool, modifiedArgs map[string]any, err error)
}

// InteractiveApprover asks the user for approval in the terminal.
type InteractiveApprover struct {
	reader *bufio.Reader
	// AutoApproveReadOnly auto-approves low-risk tools
	AutoApproveReadOnly bool
}

// NewInteractiveApprover creates a new interactive approver.
func NewInteractiveApprover(autoApproveReadOnly bool) *InteractiveApprover {
	return &InteractiveApprover{
		reader:              bufio.NewReader(os.Stdin),
		AutoApproveReadOnly: autoApproveReadOnly,
	}
}

func (a *InteractiveApprover) Approve(toolName string, args map[string]any) (bool, map[string]any, error) {
	// Format args nicely
	argsJSON, _ := json.MarshalIndent(args, "  ", "  ")

	fmt.Println()
	fmt.Println("┌─────────────────────────────────────────────┐")
	fmt.Println("│           🔧 TOOL CALL REQUEST              │")
	fmt.Println("├─────────────────────────────────────────────┤")
	fmt.Printf("│  Tool: %-37s │\n", toolName)
	fmt.Println("├─────────────────────────────────────────────┤")
	fmt.Println("│  Arguments:                                 │")
	fmt.Println("└─────────────────────────────────────────────┘")
	fmt.Printf("  %s\n", string(argsJSON))
	fmt.Println()

	for {
		fmt.Print("  Approve? [Y]es / [n]o / [e]dit args > ")
		input, err := a.reader.ReadString('\n')
		if err != nil {
			return false, nil, fmt.Errorf("failed to read input: %w", err)
		}
		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "", "y", "yes":
			fmt.Println("  ✅ Approved")
			return true, args, nil
		case "n", "no":
			fmt.Println("  ❌ Denied")
			return false, nil, nil
		case "e", "edit":
			modified, err := a.editArgs(args)
			if err != nil {
				fmt.Printf("  ⚠️  Edit failed: %v. Using original args.\n", err)
				continue
			}
			fmt.Println("  ✅ Approved with modified args")
			return true, modified, nil
		default:
			fmt.Println("  Please enter Y, n, or e")
		}
	}
}

func (a *InteractiveApprover) editArgs(args map[string]any) (map[string]any, error) {
	argsJSON, _ := json.MarshalIndent(args, "", "  ")
	fmt.Println("\n  Current args (paste modified JSON, then empty line to finish):")
	fmt.Printf("  %s\n\n", string(argsJSON))
	fmt.Print("  New JSON > ")

	var lines []string
	for {
		line, err := a.reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimRight(line, "\n\r")
		if line == "" {
			break
		}
		lines = append(lines, line)
	}

	newJSON := strings.Join(lines, "\n")
	var modified map[string]any
	if err := json.Unmarshal([]byte(newJSON), &modified); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return modified, nil
}

// AutoApprover automatically approves all tool calls (used for evals).
type AutoApprover struct{}

func (a *AutoApprover) Approve(toolName string, args map[string]any) (bool, map[string]any, error) {
	return true, args, nil
}
