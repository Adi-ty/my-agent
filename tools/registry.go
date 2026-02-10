package tools

import (
	"fmt"

	"google.golang.org/genai"
)

// Tool defines the interface every tool must implement.
type Tool interface {
	Name() string
	Description() string
	Parameters() *genai.Schema
	Execute(args map[string]any) (string, error)
}

// RiskLevel classifies how dangerous a tool call is.
type RiskLevel int

const (
	RiskLow  RiskLevel = iota // auto-approvable (read-only ops)
	RiskHigh                  // always requires human approval
)

// ToolRiskLevels maps tool names to their risk level.
var ToolRiskLevels = map[string]RiskLevel{
	"read_file":       RiskLow,
	"list_directory":  RiskLow,
	"file_info":       RiskLow,
	"search_files":    RiskLow,
	"system_info":     RiskLow,
	"get_env":         RiskLow,
	"list_processes":  RiskLow,
	"json_parse":      RiskLow,
	"json_query":      RiskLow,
	"calculate":       RiskLow,
	"open_url":        RiskLow,
	"scrape_page":     RiskLow,
	"http_request":    RiskLow,
	"execute_command": RiskHigh,
	"write_file":      RiskHigh,
	"delete_file":     RiskHigh,
}

// Registry holds all registered tools.
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new tool registry.
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

// Register adds a tool to the registry.
func (r *Registry) Register(t Tool) {
	r.tools[t.Name()] = t
}

// Get retrieves a tool by name.
func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// AllDeclarations returns Gemini-compatible function declarations for all tools.
func (r *Registry) AllDeclarations() []*genai.FunctionDeclaration {
	var decls []*genai.FunctionDeclaration
	for _, t := range r.tools {
		decls = append(decls, &genai.FunctionDeclaration{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters:  t.Parameters(),
		})
	}
	return decls
}

// Dispatch executes a tool by name with the given arguments.
func (r *Registry) Dispatch(name string, args map[string]any) (string, error) {
	t, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	return t.Execute(args)
}

// GetRiskLevel returns the risk level for a tool.
func GetRiskLevel(toolName string) RiskLevel {
	if level, ok := ToolRiskLevels[toolName]; ok {
		return level
	}
	return RiskHigh // default to high risk for unknown tools
}

// RegisterAll registers all available tools in the registry.
func RegisterAll(r *Registry) {
	// Shell
	r.Register(&ExecuteCommandTool{})

	// Filesystem
	r.Register(&ReadFileTool{})
	r.Register(&WriteFileTool{})
	r.Register(&ListDirectoryTool{})
	r.Register(&DeleteFileTool{})
	r.Register(&SearchFilesTool{})
	r.Register(&FileInfoTool{})

	// Browser
	r.Register(&OpenURLTool{})
	r.Register(&ScrapePageTool{})

	// HTTP
	r.Register(&HTTPRequestTool{})

	// JSON
	r.Register(&JSONParseTool{})
	r.Register(&JSONQueryTool{})

	// System
	r.Register(&SystemInfoTool{})
	r.Register(&GetEnvTool{})
	r.Register(&ListProcessesTool{})

	// Math
	r.Register(&CalculateTool{})
}
