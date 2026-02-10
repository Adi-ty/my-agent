package tools

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
	"google.golang.org/genai"
)

// --- OpenURLTool ---

type OpenURLTool struct{}

func (t *OpenURLTool) Name() string { return "open_url" }
func (t *OpenURLTool) Description() string {
	return "Fetch a URL and return its content as plain text (HTML tags stripped). Useful for reading web pages."
}

func (t *OpenURLTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"url": {Type: genai.TypeString, Description: "The URL to fetch"},
		},
		Required: []string{"url"},
	}
}

func (t *OpenURLTool) Execute(args map[string]any) (string, error) {
	url, ok := args["url"].(string)
	if !ok || url == "" {
		return "", fmt.Errorf("url is required")
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 100*1024)) // limit to 100KB
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	text := extractText(string(body))

	// Truncate if too long
	if len(text) > 10000 {
		text = text[:10000] + "\n\n... [truncated]"
	}

	return fmt.Sprintf("Status: %d\nURL: %s\n\n%s", resp.StatusCode, url, text), nil
}

// --- ScrapePageTool ---

type ScrapePageTool struct{}

func (t *ScrapePageTool) Name() string { return "scrape_page" }
func (t *ScrapePageTool) Description() string {
	return "Scrape a web page and extract specific content. Can extract all text, all links, or raw HTML."
}

func (t *ScrapePageTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"url": {Type: genai.TypeString, Description: "The URL to scrape"},
			"extract": {
				Type:        genai.TypeString,
				Description: "What to extract: 'text' (default), 'links', or 'html'",
			},
		},
		Required: []string{"url"},
	}
}

func (t *ScrapePageTool) Execute(args map[string]any) (string, error) {
	url, ok := args["url"].(string)
	if !ok || url == "" {
		return "", fmt.Errorf("url is required")
	}

	extractType := "text"
	if e, ok := args["extract"].(string); ok && e != "" {
		extractType = e
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 200*1024))
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	content := string(body)

	switch extractType {
	case "links":
		links := extractLinks(content, url)
		if len(links) == 0 {
			return "No links found", nil
		}
		return strings.Join(links, "\n"), nil
	case "html":
		if len(content) > 15000 {
			content = content[:15000] + "\n... [truncated]"
		}
		return content, nil
	default: // "text"
		text := extractText(content)
		if len(text) > 10000 {
			text = text[:10000] + "\n... [truncated]"
		}
		return text, nil
	}
}

// extractText strips HTML tags and returns plain text.
func extractText(htmlContent string) string {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return htmlContent
	}

	var sb strings.Builder
	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.TextNode {
			text := strings.TrimSpace(n.Data)
			if text != "" {
				sb.WriteString(text)
				sb.WriteString(" ")
			}
		}
		// Skip script and style tags
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style") {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
		// Add newlines after block elements
		if n.Type == html.ElementNode {
			switch n.Data {
			case "p", "div", "br", "h1", "h2", "h3", "h4", "h5", "h6", "li", "tr":
				sb.WriteString("\n")
			}
		}
	}
	extract(doc)
	return strings.TrimSpace(sb.String())
}

// extractLinks extracts all href links from HTML.
func extractLinks(htmlContent, baseURL string) []string {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil
	}

	var links []string
	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" && attr.Val != "" && attr.Val != "#" {
					link := attr.Val
					if strings.HasPrefix(link, "/") {
						// Make relative links absolute
						link = strings.TrimRight(baseURL, "/") + link
					}
					links = append(links, link)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}
	extract(doc)
	return links
}
