# 🤖 AI Agent

A powerful, multi-tool AI agent built in Go, powered by the Gemini API. Features multi-turn conversations, tool calling, human-in-the-loop approval, and an evaluation framework.

## Features

- **16 Tools** across 7 categories: shell, filesystem, browser, HTTP, JSON, system, math
- **Multi-turn conversations** with full context retention
- **Human-in-the-loop** approval for tool calls with risk classification
- **Eval framework** with JSON test suites, multi-turn cases, and scoring
- **Gemini API** integration with function calling

## Tools

| Category | Tools |
|----------|-------|
| **Shell** | `execute_command` — Run any shell command |
| **Filesystem** | `read_file`, `write_file`, `list_directory`, `delete_file`, `search_files`, `file_info` |
| **Browser** | `open_url`, `scrape_page` |
| **HTTP** | `http_request` — Any method with headers/body |
| **JSON** | `json_parse`, `json_query` |
| **System** | `system_info`, `get_env`, `list_processes` |
| **Math** | `calculate` — Expression evaluator with functions |

## Quick Start

```bash
# Set your API key
export GEMINI_API_KEY=your-gemini-api-key

# Build
go build -o my-agent .

# Interactive chat
./my-agent chat

# Run all evals
./my-agent eval

# Run a specific eval
./my-agent eval --case list_current_directory
```

## Human-in-the-Loop

When you use the agent in chat mode, dangerous operations require your approval:

- **Auto-approved** (low risk): `read_file`, `list_directory`, `file_info`, `system_info`, `get_env`, `json_parse`, `json_query`, `calculate`, `open_url`, `scrape_page`, `http_request`, `search_files`, `list_processes`
- **Requires approval** (high risk): `execute_command`, `write_file`, `delete_file`

When prompted, you can:
- `Y` — Approve the tool call
- `n` — Deny it (agent is informed)
- `e` — Edit the arguments before executing

## Eval System

Evals are JSON files in `evals/cases/`. Each case supports:
- **Multi-turn prompts** — sequence of messages testing context retention
- **Scoring types** — `contains`, `tool_used`, `file_exists`, `command_output`
- **Setup/cleanup commands** — prepare and clean up test environment

```bash
# Run all evals
./my-agent eval

# Run with verbose output
./my-agent eval --verbose

# Run single case
./my-agent eval --case create_and_read_file
```

## Project Structure

```
├── main.go              # CLI entrypoint
├── agent/
│   ├── agent.go         # Multi-turn agent loop
│   └── gemini.go        # Gemini API client
├── tools/
│   ├── registry.go      # Tool interface & registry
│   ├── shell.go         # Shell commands
│   ├── filesystem.go    # File operations
│   ├── browser.go       # Web scraping
│   ├── http.go          # HTTP requests
│   ├── json_tool.go     # JSON parsing
│   ├── system.go        # System info
│   └── math.go          # Calculator
├── approval/
│   └── approval.go      # Human approval system
└── evals/
    ├── runner.go         # Eval runner
    ├── scorer.go         # Scoring functions
    └── cases/            # JSON test suites
```
