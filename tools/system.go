package tools

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"google.golang.org/genai"
)

// --- SystemInfoTool ---

type SystemInfoTool struct{}

func (t *SystemInfoTool) Name() string { return "system_info" }
func (t *SystemInfoTool) Description() string {
	return "Get system information: OS, architecture, hostname, Go version, number of CPUs, and memory stats."
}

func (t *SystemInfoTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type:       genai.TypeObject,
		Properties: map[string]*genai.Schema{},
	}
}

func (t *SystemInfoTool) Execute(args map[string]any) (string, error) {
	hostname, _ := os.Hostname()
	wd, _ := os.Getwd()

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	info := fmt.Sprintf(`OS: %s
Architecture: %s
Hostname: %s
Working Directory: %s
Go Version: %s
CPUs: %d
Memory (Alloc): %s
Memory (Sys): %s`,
		runtime.GOOS,
		runtime.GOARCH,
		hostname,
		wd,
		runtime.Version(),
		runtime.NumCPU(),
		humanSize(int64(memStats.Alloc)),
		humanSize(int64(memStats.Sys)),
	)

	return info, nil
}

// --- GetEnvTool ---

type GetEnvTool struct{}

func (t *GetEnvTool) Name() string { return "get_env" }
func (t *GetEnvTool) Description() string {
	return "Get the value of an environment variable."
}

func (t *GetEnvTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"name": {Type: genai.TypeString, Description: "Name of the environment variable"},
		},
		Required: []string{"name"},
	}
}

func (t *GetEnvTool) Execute(args map[string]any) (string, error) {
	name, ok := args["name"].(string)
	if !ok || name == "" {
		return "", fmt.Errorf("name is required")
	}
	val := os.Getenv(name)
	if val == "" {
		return fmt.Sprintf("Environment variable '%s' is not set", name), nil
	}
	return val, nil
}

// --- ListProcessesTool ---

type ListProcessesTool struct{}

func (t *ListProcessesTool) Name() string { return "list_processes" }
func (t *ListProcessesTool) Description() string {
	return "List running processes on the system. Shows PID, CPU%, MEM%, and command."
}

func (t *ListProcessesTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"filter": {
				Type:        genai.TypeString,
				Description: "Optional: filter processes by name (case-insensitive substring match)",
			},
		},
	}
}

func (t *ListProcessesTool) Execute(args map[string]any) (string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("tasklist")
	} else {
		cmd = exec.Command("ps", "aux", "--sort=-pcpu")
	}

	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to list processes: %w", err)
	}

	result := out.String()

	// Apply filter if provided
	if filter, ok := args["filter"].(string); ok && filter != "" {
		lines := strings.Split(result, "\n")
		var filtered []string
		for i, line := range lines {
			if i == 0 || strings.Contains(strings.ToLower(line), strings.ToLower(filter)) {
				filtered = append(filtered, line)
			}
		}
		result = strings.Join(filtered, "\n")
	}

	// Limit output
	lines := strings.Split(result, "\n")
	if len(lines) > 50 {
		lines = append(lines[:50], fmt.Sprintf("\n... and %d more processes", len(lines)-50))
		result = strings.Join(lines, "\n")
	}

	return result, nil
}
