package agent

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"my-agent/approval"
	"my-agent/tools"

	"google.golang.org/genai"
)

const defaultSystemPrompt = `You are a powerful AI agent with access to many tools. You can:
- Execute shell commands on the user's system
- Read, write, search, and manage files
- Browse and scrape web pages
- Make HTTP requests to APIs
- Parse and query JSON data
- Get system information
- Perform mathematical calculations

IMPORTANT GUIDELINES:
1. Use tools to accomplish tasks. Don't just describe what you would do — actually do it.
2. When a task requires multiple steps, execute them one at a time.
3. Always verify your work by reading back files you've written or checking command output.
4. Be careful with destructive operations (delete, overwrite). Confirm the path is correct.
5. If a command fails, analyze the error and try an alternative approach.
6. Provide clear explanations of what you're doing and why.
7. When working with files, use absolute paths when possible.`

// Agent is the main agent that orchestrates conversations with Gemini and tool execution.
type Agent struct {
	gemini   *GeminiClient
	registry *tools.Registry
	approver approval.Approver
	history  []*genai.Content
	system   string
	verbose  bool
}

// NewAgent creates a new agent.
func NewAgent(gemini *GeminiClient, registry *tools.Registry, approver approval.Approver, verbose bool) *Agent {
	return &Agent{
		gemini:   gemini,
		registry: registry,
		approver: approver,
		history:  make([]*genai.Content, 0),
		system:   defaultSystemPrompt,
		verbose:  verbose,
	}
}

// SetSystemPrompt overrides the default system prompt.
func (a *Agent) SetSystemPrompt(prompt string) {
	a.system = prompt
}

// RunInteractive starts an interactive chat loop.
func (a *Agent) RunInteractive() error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════╗")
	fmt.Println("║          🤖 AI Agent v1.0                    ║")
	fmt.Println("║   Type your request, or 'quit' to exit.      ║")
	fmt.Println("║   Tools: shell, files, browser, HTTP, json,  ║")
	fmt.Println("║          system, math                        ║")
	fmt.Println("╚══════════════════════════════════════════════╝")
	fmt.Println()

	for {
		fmt.Print("You > ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}
		if input == "quit" || input == "exit" {
			fmt.Println("\n👋 Goodbye!")
			return nil
		}
		if input == "/clear" {
			a.history = make([]*genai.Content, 0)
			fmt.Println("🗑️  Conversation cleared.")
			continue
		}
		if input == "/history" {
			fmt.Printf("📜 %d messages in history\n", len(a.history))
			continue
		}

		if err := a.ProcessMessage(input); err != nil {
			fmt.Printf("\n⚠️  Error: %v\n\n", err)
		}
	}
}

// ProcessMessage handles a single user message through the full tool-calling loop.
func (a *Agent) ProcessMessage(userMessage string) error {
	// Add user message to history
	a.history = append(a.history, &genai.Content{
		Role:  "user",
		Parts: []*genai.Part{genai.NewPartFromText(userMessage)},
	})

	ctx := context.Background()
	maxIterations := 20 // prevent infinite loops

	for i := 0; i < maxIterations; i++ {
		// Call Gemini
		resp, err := a.gemini.Chat(ctx, a.history, a.registry, a.system)
		if err != nil {
			return fmt.Errorf("Gemini API call failed: %w", err)
		}

		// Check for tool calls
		toolCalls := ExtractToolCalls(resp)

		if len(toolCalls) == 0 {
			// No tool calls — this is a text response
			text := ExtractText(resp)
			if text != "" {
				fmt.Printf("\nAgent > %s\n\n", text)
				a.history = append(a.history, &genai.Content{
					Role:  "model",
					Parts: []*genai.Part{genai.NewPartFromText(text)},
				})
			}
			return nil
		}

		// We have tool calls — add model's response to history
		a.history = append(a.history, resp.Candidates[0].Content)

		// Process each tool call
		var results []ToolResult
		for _, call := range toolCalls {
			if a.verbose {
				fmt.Printf("\n🔧 Tool call: %s\n", call.Name)
			}

			// Get approval
			approved, modifiedArgs, err := a.approver.Approve(call.Name, call.Args)
			if err != nil {
				return fmt.Errorf("approval error: %w", err)
			}

			if !approved {
				results = append(results, ToolResult{
					Name:  call.Name,
					Error: "Tool call was denied by the user.",
				})
				fmt.Printf("  ⏭️  Skipped: %s (denied)\n", call.Name)
				continue
			}

			// Use modified args if provided
			args := call.Args
			if modifiedArgs != nil {
				args = modifiedArgs
			}

			// Execute the tool
			fmt.Printf("  ⚡ Executing: %s...\n", call.Name)
			output, err := a.registry.Dispatch(call.Name, args)
			if err != nil {
				results = append(results, ToolResult{
					Name:  call.Name,
					Error: err.Error(),
				})
				fmt.Printf("  ❌ Error: %v\n", err)
			} else {
				results = append(results, ToolResult{
					Name:   call.Name,
					Output: output,
				})
				// Show truncated output
				preview := output
				if len(preview) > 300 {
					preview = preview[:300] + "..."
				}
				fmt.Printf("  ✅ Result: %s\n", preview)
			}
		}

		// Add tool results to history
		a.history = append(a.history, BuildFunctionResponseContent(results))
	}

	return fmt.Errorf("max iterations (%d) reached — possible infinite loop", maxIterations)
}

// RunSinglePrompt processes one prompt and returns the final text response (used by evals).
func (a *Agent) RunSinglePrompt(prompt string) (string, []string, error) {
	a.history = append(a.history, &genai.Content{
		Role:  "user",
		Parts: []*genai.Part{genai.NewPartFromText(prompt)},
	})

	ctx := context.Background()
	maxIterations := 15
	var toolsUsed []string

	for i := 0; i < maxIterations; i++ {
		resp, err := a.gemini.Chat(ctx, a.history, a.registry, a.system)
		if err != nil {
			return "", toolsUsed, err
		}

		toolCalls := ExtractToolCalls(resp)

		if len(toolCalls) == 0 {
			text := ExtractText(resp)
			a.history = append(a.history, &genai.Content{
				Role:  "model",
				Parts: []*genai.Part{genai.NewPartFromText(text)},
			})
			return text, toolsUsed, nil
		}

		a.history = append(a.history, resp.Candidates[0].Content)

		var results []ToolResult
		for _, call := range toolCalls {
			toolsUsed = append(toolsUsed, call.Name)
			approved, args, _ := a.approver.Approve(call.Name, call.Args)
			if !approved {
				results = append(results, ToolResult{Name: call.Name, Error: "denied"})
				continue
			}
			if args == nil {
				args = call.Args
			}
			output, err := a.registry.Dispatch(call.Name, args)
			if err != nil {
				results = append(results, ToolResult{Name: call.Name, Error: err.Error()})
			} else {
				results = append(results, ToolResult{Name: call.Name, Output: output})
			}
		}

		a.history = append(a.history, BuildFunctionResponseContent(results))
	}

	return "", toolsUsed, fmt.Errorf("max iterations reached")
}

// ClearHistory resets conversation history.
func (a *Agent) ClearHistory() {
	a.history = make([]*genai.Content, 0)
}
