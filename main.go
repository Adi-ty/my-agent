package main

import (
	"fmt"
	"os"

	"my-agent/agent"
	"my-agent/approval"
	"my-agent/evals"
	"my-agent/tools"
)

const defaultModel = "gemini-2.5-flash"

func main() {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ GEMINI_API_KEY environment variable is required")
		fmt.Println("   export GEMINI_API_KEY=your-api-key")
		os.Exit(1)
	}

	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		model = defaultModel
	}

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "chat":
		runChat(apiKey, model)
	case "eval":
		runEval(apiKey, model)
	default:
		printUsage()
		os.Exit(1)
	}
}

func runChat(apiKey, model string) {
	gemini, err := agent.NewGeminiClient(apiKey, model)
	if err != nil {
		fmt.Printf("❌ Failed to create Gemini client: %v\n", err)
		os.Exit(1)
	}

	registry := tools.NewRegistry()
	tools.RegisterAll(registry)

	approver := approval.NewInteractiveApprover(true)
	ag := agent.NewAgent(gemini, registry, approver, false)

	if err := ag.RunInteractive(); err != nil {
		fmt.Printf("❌ Agent error: %v\n", err)
		os.Exit(1)
	}
}

func runEval(apiKey, model string) {
	// Find eval cases directory
	caseDir := "evals/cases"
	if _, err := os.Stat(caseDir); os.IsNotExist(err) {
		// Try relative to executable
		ex, _ := os.Executable()
		caseDir = fmt.Sprintf("%s/../evals/cases", ex)
	}

	verbose := false
	for _, arg := range os.Args[2:] {
		if arg == "--verbose" || arg == "-v" {
			verbose = true
		}
	}

	runner := evals.NewRunner(apiKey, model, caseDir, verbose)

	// Check if running a specific case
	for i, arg := range os.Args[2:] {
		if (arg == "--case" || arg == "-c") && i+3 < len(os.Args) {
			caseName := os.Args[i+3]
			fmt.Printf("🧪 Running single eval: %s\n", caseName)
			result, err := runner.RunSingleCase(caseName)
			if err != nil {
				fmt.Printf("❌ %v\n", err)
				os.Exit(1)
			}
			evals.PrintSummary([]evals.EvalResult{*result})
			if !result.Passed {
				os.Exit(1)
			}
			return
		}
	}

	fmt.Println("🧪 Running all eval suites...")
	results, err := runner.RunAll()
	if err != nil {
		fmt.Printf("❌ Failed to run evals: %v\n", err)
		os.Exit(1)
	}

	evals.PrintSummary(results)

	// Exit with error if any failed
	for _, r := range results {
		if !r.Passed {
			os.Exit(1)
		}
	}
}

func printUsage() {
	fmt.Println(`
🤖 AI Agent - A powerful tool-calling agent powered by Gemini

Usage:
  my-agent <command> [options]

Commands:
  chat                    Start interactive chat with the agent
  eval                    Run all evaluation test cases
  eval --case <name>      Run a specific eval case
  eval --verbose          Show detailed tool call output

Environment:
  GEMINI_API_KEY          Required. Your Gemini API key.
  GEMINI_MODEL            Optional. Model to use (default: gemini-2.5-flash).

Examples:
  export GEMINI_API_KEY=your-key
  my-agent chat
  my-agent eval
  my-agent eval --case list_current_directory
  my-agent eval --verbose`)
}
