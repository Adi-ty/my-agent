package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/genai"
)

// --- ReadFileTool ---

type ReadFileTool struct{}

func (t *ReadFileTool) Name() string { return "read_file" }
func (t *ReadFileTool) Description() string {
	return "Read the contents of a file at the given path. Returns the file content as a string."
}

func (t *ReadFileTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"path": {Type: genai.TypeString, Description: "Absolute or relative path to the file"},
		},
		Required: []string{"path"},
	}
}

func (t *ReadFileTool) Execute(args map[string]any) (string, error) {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path is required")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	return string(data), nil
}

// --- WriteFileTool ---

type WriteFileTool struct{}

func (t *WriteFileTool) Name() string { return "write_file" }
func (t *WriteFileTool) Description() string {
	return "Write content to a file. Creates the file and parent directories if they don't exist. Overwrites existing content."
}

func (t *WriteFileTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"path":    {Type: genai.TypeString, Description: "Path to the file to write"},
			"content": {Type: genai.TypeString, Description: "Content to write to the file"},
		},
		Required: []string{"path", "content"},
	}
}

func (t *WriteFileTool) Execute(args map[string]any) (string, error) {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path is required")
	}
	content, _ := args["content"].(string)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create directories: %w", err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}
	return fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path), nil
}

// --- ListDirectoryTool ---

type ListDirectoryTool struct{}

func (t *ListDirectoryTool) Name() string { return "list_directory" }
func (t *ListDirectoryTool) Description() string {
	return "List files and directories at the given path. Can optionally list recursively."
}

func (t *ListDirectoryTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"path":      {Type: genai.TypeString, Description: "Directory path to list"},
			"recursive": {Type: genai.TypeBoolean, Description: "If true, list recursively (default: false)"},
		},
		Required: []string{"path"},
	}
}

func (t *ListDirectoryTool) Execute(args map[string]any) (string, error) {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path is required")
	}
	recursive, _ := args["recursive"].(bool)

	var entries []string

	if recursive {
		err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // skip errors
			}
			rel, _ := filepath.Rel(path, p)
			if rel == "." {
				return nil
			}
			prefix := "📄 "
			if info.IsDir() {
				prefix = "📁 "
			}
			entries = append(entries, fmt.Sprintf("%s%s (%s)", prefix, rel, humanSize(info.Size())))
			return nil
		})
		if err != nil {
			return "", fmt.Errorf("failed to walk directory: %w", err)
		}
	} else {
		dirEntries, err := os.ReadDir(path)
		if err != nil {
			return "", fmt.Errorf("failed to read directory: %w", err)
		}
		for _, e := range dirEntries {
			info, err := e.Info()
			if err != nil {
				continue
			}
			prefix := "📄 "
			if e.IsDir() {
				prefix = "📁 "
			}
			entries = append(entries, fmt.Sprintf("%s%s (%s)", prefix, e.Name(), humanSize(info.Size())))
		}
	}

	if len(entries) == 0 {
		return "Directory is empty", nil
	}
	return strings.Join(entries, "\n"), nil
}

// --- DeleteFileTool ---

type DeleteFileTool struct{}

func (t *DeleteFileTool) Name() string { return "delete_file" }
func (t *DeleteFileTool) Description() string {
	return "Delete a file or directory (recursively). Use with caution."
}

func (t *DeleteFileTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"path": {Type: genai.TypeString, Description: "Path to the file or directory to delete"},
		},
		Required: []string{"path"},
	}
}

func (t *DeleteFileTool) Execute(args map[string]any) (string, error) {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path is required")
	}
	if err := os.RemoveAll(path); err != nil {
		return "", fmt.Errorf("failed to delete: %w", err)
	}
	return fmt.Sprintf("Successfully deleted: %s", path), nil
}

// --- SearchFilesTool ---

type SearchFilesTool struct{}

func (t *SearchFilesTool) Name() string { return "search_files" }
func (t *SearchFilesTool) Description() string {
	return "Search for files matching a pattern in a directory, and optionally grep for content within files."
}

func (t *SearchFilesTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"directory": {Type: genai.TypeString, Description: "Directory to search in"},
			"pattern": {
				Type:        genai.TypeString,
				Description: "Text pattern to search for inside files (grep). Leave empty to just find files by name.",
			},
			"file_pattern": {
				Type:        genai.TypeString,
				Description: "Glob pattern for file names (e.g., '*.go', '*.txt'). Default: '*'",
			},
		},
		Required: []string{"directory"},
	}
}

func (t *SearchFilesTool) Execute(args map[string]any) (string, error) {
	dir, ok := args["directory"].(string)
	if !ok || dir == "" {
		return "", fmt.Errorf("directory is required")
	}

	filePattern := "*"
	if fp, ok := args["file_pattern"].(string); ok && fp != "" {
		filePattern = fp
	}

	textPattern, _ := args["pattern"].(string)

	var results []string
	count := 0
	maxResults := 50

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || count >= maxResults {
			return nil
		}

		matched, _ := filepath.Match(filePattern, info.Name())
		if !matched {
			return nil
		}

		if textPattern == "" {
			rel, _ := filepath.Rel(dir, path)
			results = append(results, rel)
			count++
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if strings.Contains(line, textPattern) {
				rel, _ := filepath.Rel(dir, path)
				results = append(results, fmt.Sprintf("%s:%d: %s", rel, i+1, strings.TrimSpace(line)))
				count++
				if count >= maxResults {
					return nil
				}
			}
		}
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("search failed: %w", err)
	}

	if len(results) == 0 {
		return "No matches found", nil
	}
	return strings.Join(results, "\n"), nil
}

// --- FileInfoTool ---

type FileInfoTool struct{}

func (t *FileInfoTool) Name() string { return "file_info" }
func (t *FileInfoTool) Description() string {
	return "Get detailed information about a file: size, permissions, modification time, type."
}

func (t *FileInfoTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"path": {Type: genai.TypeString, Description: "Path to the file"},
		},
		Required: []string{"path"},
	}
}

func (t *FileInfoTool) Execute(args map[string]any) (string, error) {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path is required")
	}

	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	fileType := "file"
	if info.IsDir() {
		fileType = "directory"
	}

	return fmt.Sprintf("Name: %s\nType: %s\nSize: %s (%d bytes)\nPermissions: %s\nModified: %s",
		info.Name(), fileType, humanSize(info.Size()), info.Size(),
		info.Mode().String(), info.ModTime().Format(time.RFC3339)), nil
}

// humanSize formats byte size to human readable format.
func humanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
