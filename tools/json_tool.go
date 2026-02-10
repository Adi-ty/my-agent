package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// --- JSONParseTool ---

type JSONParseTool struct{}

func (t *JSONParseTool) Name() string { return "json_parse" }
func (t *JSONParseTool) Description() string {
	return "Parse and pretty-print a JSON string. Useful for formatting and validating JSON."
}

func (t *JSONParseTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"input": {Type: genai.TypeString, Description: "The JSON string to parse"},
		},
		Required: []string{"input"},
	}
}

func (t *JSONParseTool) Execute(args map[string]any) (string, error) {
	input, ok := args["input"].(string)
	if !ok || input == "" {
		return "", fmt.Errorf("input is required")
	}

	var parsed any
	if err := json.Unmarshal([]byte(input), &parsed); err != nil {
		return "", fmt.Errorf("invalid JSON: %w", err)
	}

	pretty, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to format JSON: %w", err)
	}

	return string(pretty), nil
}

// --- JSONQueryTool ---

type JSONQueryTool struct{}

func (t *JSONQueryTool) Name() string { return "json_query" }
func (t *JSONQueryTool) Description() string {
	return "Query a JSON string using a dot-notation path. Example paths: 'name', 'users.0.email', 'config.database.host'"
}

func (t *JSONQueryTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"input": {Type: genai.TypeString, Description: "The JSON string to query"},
			"path":  {Type: genai.TypeString, Description: "Dot-notation path to extract (e.g., 'data.items.0.name')"},
		},
		Required: []string{"input", "path"},
	}
}

func (t *JSONQueryTool) Execute(args map[string]any) (string, error) {
	input, ok := args["input"].(string)
	if !ok || input == "" {
		return "", fmt.Errorf("input is required")
	}
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path is required")
	}

	var parsed any
	if err := json.Unmarshal([]byte(input), &parsed); err != nil {
		return "", fmt.Errorf("invalid JSON: %w", err)
	}

	result, err := queryJSON(parsed, strings.Split(path, "."))
	if err != nil {
		return "", err
	}

	// Format the result
	switch v := result.(type) {
	case string:
		return v, nil
	case float64:
		return fmt.Sprintf("%g", v), nil
	case bool:
		return fmt.Sprintf("%t", v), nil
	case nil:
		return "null", nil
	default:
		pretty, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return fmt.Sprintf("%v", v), nil
		}
		return string(pretty), nil
	}
}

func queryJSON(data any, parts []string) (any, error) {
	if len(parts) == 0 {
		return data, nil
	}

	key := parts[0]
	rest := parts[1:]

	switch v := data.(type) {
	case map[string]any:
		val, ok := v[key]
		if !ok {
			return nil, fmt.Errorf("key '%s' not found", key)
		}
		return queryJSON(val, rest)
	case []any:
		var idx int
		if _, err := fmt.Sscanf(key, "%d", &idx); err != nil {
			return nil, fmt.Errorf("expected array index, got '%s'", key)
		}
		if idx < 0 || idx >= len(v) {
			return nil, fmt.Errorf("array index %d out of bounds (length %d)", idx, len(v))
		}
		return queryJSON(v[idx], rest)
	default:
		return nil, fmt.Errorf("cannot traverse into %T with key '%s'", data, key)
	}
}
