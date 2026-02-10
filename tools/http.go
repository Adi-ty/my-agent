package tools

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"google.golang.org/genai"
)

// HTTPRequestTool makes generic HTTP requests.
type HTTPRequestTool struct{}

func (t *HTTPRequestTool) Name() string { return "http_request" }

func (t *HTTPRequestTool) Description() string {
	return "Make an HTTP request to any URL. Supports GET, POST, PUT, DELETE, PATCH methods. Can send custom headers and body."
}

func (t *HTTPRequestTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"method": {
				Type:        genai.TypeString,
				Description: "HTTP method: GET, POST, PUT, DELETE, PATCH",
			},
			"url": {Type: genai.TypeString, Description: "The request URL"},
			"headers": {
				Type:        genai.TypeObject,
				Description: "Request headers as key-value pairs",
				Properties: map[string]*genai.Schema{
					"Content-Type":  {Type: genai.TypeString},
					"Authorization": {Type: genai.TypeString},
				},
			},
			"body": {
				Type:        genai.TypeString,
				Description: "Request body (for POST, PUT, PATCH)",
			},
			"timeout_seconds": {
				Type:        genai.TypeInteger,
				Description: "Request timeout in seconds (default: 30)",
			},
		},
		Required: []string{"method", "url"},
	}
}

func (t *HTTPRequestTool) Execute(args map[string]any) (string, error) {
	method, ok := args["method"].(string)
	if !ok || method == "" {
		return "", fmt.Errorf("method is required")
	}
	method = strings.ToUpper(method)

	url, ok := args["url"].(string)
	if !ok || url == "" {
		return "", fmt.Errorf("url is required")
	}

	timeout := 30
	if t, ok := args["timeout_seconds"].(float64); ok {
		timeout = int(t)
	}

	var bodyReader io.Reader
	if body, ok := args["body"].(string); ok && body != "" {
		bodyReader = strings.NewReader(body)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	if headers, ok := args["headers"].(map[string]any); ok {
		for k, v := range headers {
			if vs, ok := v.(string); ok {
				req.Header.Set(k, vs)
			}
		}
	}

	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 100*1024))
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// Format response headers
	var headerLines []string
	for k, v := range resp.Header {
		headerLines = append(headerLines, fmt.Sprintf("  %s: %s", k, strings.Join(v, ", ")))
	}

	result := fmt.Sprintf("Status: %d %s\nHeaders:\n%s\n\nBody:\n%s",
		resp.StatusCode, resp.Status,
		strings.Join(headerLines, "\n"),
		string(respBody))

	if len(result) > 15000 {
		result = result[:15000] + "\n... [truncated]"
	}

	return result, nil
}
