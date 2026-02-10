package agent

import (
	"context"
	"fmt"
	"log"

	"my-agent/tools"

	"google.golang.org/genai"
)

// GeminiClient wraps the Gemini API for tool-calling conversations.
type GeminiClient struct {
	client *genai.Client
	model  string
}

// NewGeminiClient creates a new Gemini client.
func NewGeminiClient(apiKey string, model string) (*GeminiClient, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}
	return &GeminiClient{client: client, model: model}, nil
}

// Chat sends a multi-turn conversation with tool declarations to Gemini.
func (g *GeminiClient) Chat(ctx context.Context, history []*genai.Content, registry *tools.Registry, systemPrompt string) (*genai.GenerateContentResponse, error) {
	config := &genai.GenerateContentConfig{
		Tools: []*genai.Tool{
			{FunctionDeclarations: registry.AllDeclarations()},
		},
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{genai.NewPartFromText(systemPrompt)},
		},
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.model, history, config)
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	return resp, nil
}

// ExtractToolCalls extracts function calls from a response.
func ExtractToolCalls(resp *genai.GenerateContentResponse) []*genai.FunctionCall {
	var calls []*genai.FunctionCall
	if resp == nil || len(resp.Candidates) == 0 {
		return calls
	}
	for _, part := range resp.Candidates[0].Content.Parts {
		if part.FunctionCall != nil {
			calls = append(calls, part.FunctionCall)
		}
	}
	return calls
}

// ExtractText extracts text content from a response.
func ExtractText(resp *genai.GenerateContentResponse) string {
	if resp == nil || len(resp.Candidates) == 0 {
		return ""
	}
	var text string
	for _, part := range resp.Candidates[0].Content.Parts {
		if part.Text != "" {
			text += part.Text
		}
	}
	return text
}

// BuildFunctionResponseContent builds a Content with function results.
func BuildFunctionResponseContent(results []ToolResult) *genai.Content {
	var parts []*genai.Part
	for _, r := range results {
		response := map[string]any{
			"result": r.Output,
		}
		if r.Error != "" {
			response["error"] = r.Error
		}
		fr := &genai.FunctionResponse{
			Name:     r.Name,
			Response: response,
		}
		parts = append(parts, &genai.Part{FunctionResponse: fr})
	}
	return &genai.Content{
		Role:  "function",
		Parts: parts,
	}
}

// ToolResult holds the output of a tool execution.
type ToolResult struct {
	Name   string
	Output string
	Error  string
}

func init() {
	// Suppress default log prefix
	log.SetFlags(0)
}
