package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"my-agent/agent"
	"my-agent/approval"
	"my-agent/tools"
)

// EvalCase defines a single evaluation test case.
type EvalCase struct {
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Prompts           []string `json:"prompts"` // multi-turn: list of prompts in sequence
	ExpectedOutput    string   `json:"expected_output"`
	ExpectedToolCalls []string `json:"expected_tool_calls"`
	CheckType         string   `json:"check_type"` // "contains", "tool_used", "file_exists", "command_output"
	CheckValue        string   `json:"check_value"`
	MaxTurns          int      `json:"max_turns"`
	SetupCommands     []string `json:"setup_commands"`
	CleanupCommands   []string `json:"cleanup_commands"`
}

// EvalResult holds the result of running one eval case.
type EvalResult struct {
	Name      string        `json:"name"`
	Passed    bool          `json:"passed"`
	Output    string        `json:"output"`
	ToolsUsed []string      `json:"tools_used"`
	Error     string        `json:"error,omitempty"`
	Duration  time.Duration `json:"duration"`
	Details   string        `json:"details"`
}

// EvalSuite holds a collection of eval cases.
type EvalSuite struct {
	Name  string     `json:"name"`
	Cases []EvalCase `json:"cases"`
}

// Runner executes eval suites.
type Runner struct {
	apiKey    string
	model     string
	verbose   bool
	caseDir   string
}

// NewRunner creates a new eval runner.
func NewRunner(apiKey, model, caseDir string, verbose bool) *Runner {
	return &Runner{
		apiKey:  apiKey,
		model:   model,
		verbose: verbose,
		caseDir: caseDir,
	}
}

// LoadSuites loads all eval suites from JSON files in the case directory.
func (r *Runner) LoadSuites() ([]EvalSuite, error) {
	files, err := filepath.Glob(filepath.Join(r.caseDir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to find eval files: %w", err)
	}

	var suites []EvalSuite
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", f, err)
		}
		var suite EvalSuite
		if err := json.Unmarshal(data, &suite); err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", f, err)
		}
		if suite.Name == "" {
			suite.Name = filepath.Base(f)
		}
		suites = append(suites, suite)
	}
	return suites, nil
}

// RunAll runs all eval suites and returns results.
func (r *Runner) RunAll() ([]EvalResult, error) {
	suites, err := r.LoadSuites()
	if err != nil {
		return nil, err
	}

	var allResults []EvalResult
	for _, suite := range suites {
		fmt.Printf("\n📋 Running suite: %s (%d cases)\n", suite.Name, len(suite.Cases))
		fmt.Println(strings.Repeat("─", 50))

		for _, tc := range suite.Cases {
			result := r.RunCase(tc)
			allResults = append(allResults, result)

			status := "✅ PASS"
			if !result.Passed {
				status = "❌ FAIL"
			}
			fmt.Printf("  %s  %s (%.1fs)\n", status, result.Name, result.Duration.Seconds())
			if !result.Passed && result.Error != "" {
				fmt.Printf("         Error: %s\n", result.Error)
			}
			if !result.Passed && result.Details != "" {
				fmt.Printf("         Details: %s\n", result.Details)
			}
		}
	}

	return allResults, nil
}

// RunCase runs a single eval case.
func (r *Runner) RunCase(tc EvalCase) EvalResult {
	start := time.Now()

	result := EvalResult{
		Name: tc.Name,
	}

	// Create agent with auto-approver for evals
	gemini, err := agent.NewGeminiClient(r.apiKey, r.model)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to create Gemini client: %v", err)
		result.Duration = time.Since(start)
		return result
	}

	registry := tools.NewRegistry()
	tools.RegisterAll(registry)

	autoApprover := &approval.AutoApprover{}
	ag := agent.NewAgent(gemini, registry, autoApprover, r.verbose)

	// Run setup commands
	for _, cmd := range tc.SetupCommands {
		shellTool := &tools.ExecuteCommandTool{}
		_, err := shellTool.Execute(map[string]any{"command": cmd})
		if err != nil {
			result.Error = fmt.Sprintf("Setup command failed: %v", err)
			result.Duration = time.Since(start)
			return result
		}
	}

	// Process prompts (multi-turn)
	var finalOutput string
	var allToolsUsed []string
	for _, prompt := range tc.Prompts {
		output, toolsUsed, err := ag.RunSinglePrompt(prompt)
		if err != nil {
			result.Error = fmt.Sprintf("Agent error: %v", err)
			result.Duration = time.Since(start)
			// Run cleanup even on failure
			r.runCleanup(tc.CleanupCommands)
			return result
		}
		finalOutput = output
		allToolsUsed = append(allToolsUsed, toolsUsed...)
	}

	result.Output = finalOutput
	result.ToolsUsed = allToolsUsed
	result.Duration = time.Since(start)

	// Score the result
	result.Passed, result.Details = Score(tc, result)

	// Run cleanup
	r.runCleanup(tc.CleanupCommands)

	return result
}

// RunSingleCase finds and runs a single case by name.
func (r *Runner) RunSingleCase(name string) (*EvalResult, error) {
	suites, err := r.LoadSuites()
	if err != nil {
		return nil, err
	}

	for _, suite := range suites {
		for _, tc := range suite.Cases {
			if tc.Name == name {
				result := r.RunCase(tc)
				return &result, nil
			}
		}
	}
	return nil, fmt.Errorf("eval case '%s' not found", name)
}

func (r *Runner) runCleanup(commands []string) {
	for _, cmd := range commands {
		shellTool := &tools.ExecuteCommandTool{}
		shellTool.Execute(map[string]any{"command": cmd})
	}
}

// PrintSummary prints a summary of eval results.
func PrintSummary(results []EvalResult) {
	passed := 0
	failed := 0
	totalDuration := time.Duration(0)

	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
		totalDuration += r.Duration
	}

	total := passed + failed
	pct := float64(0)
	if total > 0 {
		pct = float64(passed) / float64(total) * 100
	}

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════╗")
	fmt.Println("║              📊 EVAL RESULTS                 ║")
	fmt.Println("╠══════════════════════════════════════════════╣")
	fmt.Printf("║  Total:   %-34d ║\n", total)
	fmt.Printf("║  Passed:  %-34d ║\n", passed)
	fmt.Printf("║  Failed:  %-34d ║\n", failed)
	fmt.Printf("║  Score:   %-33.1f%% ║\n", pct)
	fmt.Printf("║  Time:    %-34s ║\n", totalDuration.Round(time.Millisecond))
	fmt.Println("╚══════════════════════════════════════════════╝")

	if failed > 0 {
		fmt.Println("\n❌ Failed cases:")
		for _, r := range results {
			if !r.Passed {
				fmt.Printf("  • %s", r.Name)
				if r.Error != "" {
					fmt.Printf(" — %s", r.Error)
				}
				if r.Details != "" {
					fmt.Printf(" — %s", r.Details)
				}
				fmt.Println()
			}
		}
	}
}
