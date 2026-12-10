// Package ollama is a small client for the three Ollama Cloud endpoints the
// holiday fetch uses: chat with tools, web search and web fetch
// (202611292323-use-ollama-cloud-for-the-holiday-fetch). All of the API's
// JSON shapes live here.
package ollama

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// DefaultBaseURL is Ollama Cloud. OLLAMA_HOST overrides it, which is how the
// tests point the binary at a fake server.
const DefaultBaseURL = "https://ollama.com"

// Client calls Ollama Cloud with an API key.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// NewClient makes a client. apiKey must not be empty: the caller checks it
// where the key is read.
func NewClient(baseURL, apiKey string, httpClient *http.Client) Client {
	return Client{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, http: httpClient}
}

// Message is one chat message. An assistant message may carry tool calls; a
// tool message carries a tool's result and the tool's name.
type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	ToolName  string     `json:"tool_name,omitempty"`
}

// ToolCall is the model asking to run one tool.
type ToolCall struct {
	Function FunctionCall `json:"function"`
}

// FunctionCall names the tool and holds its arguments as raw JSON.
type FunctionCall struct {
	Name      string         `json:"name"`
	Arguments jsontext.Value `json:"arguments,omitzero"`
}

// Tool describes a function the model may call. Parameters is a JSON Schema.
type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function is a tool's name, what it does and the schema of its arguments.
type Function struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  jsontext.Value `json:"parameters"`
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools,omitempty"`
	// Format is a JSON Schema the reply's content must follow. Ollama enforces
	// it while generating, unlike tool parameter schemas.
	Format jsontext.Value `json:"format,omitzero"`
	Stream bool           `json:"stream"`
}

type chatResponse struct {
	Message Message `json:"message"`
}

// Chat sends the conversation and returns the model's reply.
func (c Client) Chat(ctx context.Context, model string, messages []Message, tools []Tool) (Message, error) {
	resp, err := c.post[chatResponse](ctx, "/api/chat", chatRequest{Model: model, Messages: messages, Tools: tools})
	return resp.Message, err
}

// ChatJSON sends the conversation with no tools and returns the reply's
// content, which Ollama forces to follow schema.
func (c Client) ChatJSON(ctx context.Context, model string, messages []Message, schema jsontext.Value) (string, error) {
	resp, err := c.post[chatResponse](ctx, "/api/chat", chatRequest{Model: model, Messages: messages, Format: schema})
	return resp.Message.Content, err
}

// SearchResult is one web search hit.
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

// WebSearch searches the web and returns at most maxResults hits.
func (c Client) WebSearch(ctx context.Context, query string, maxResults int) ([]SearchResult, error) {
	type request struct {
		Query      string `json:"query"`
		MaxResults int    `json:"max_results"`
	}
	resp, err := c.post[struct {
		Results []SearchResult `json:"results"`
	}](ctx, "/api/web_search", request{Query: query, MaxResults: maxResults})
	return resp.Results, err
}

// Page is a fetched web page as text.
type Page struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Links   []string `json:"links"`
}

// WebFetch fetches one page.
func (c Client) WebFetch(ctx context.Context, url string) (Page, error) {
	type request struct {
		URL string `json:"url"`
	}
	return c.post[Page](ctx, "/api/web_fetch", request{URL: url})
}

// post sends body as JSON and decodes a 200 response into T. Any other status
// becomes an error that shows the status and the start of the response.
func (c Client) post[T any](ctx context.Context, path string, body any) (T, error) {
	var out T
	payload, err := json.Marshal(body)
	if err != nil {
		return out, fmt.Errorf("ollama %s: %w", path, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return out, fmt.Errorf("ollama %s: %w", path, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return out, fmt.Errorf("ollama %s: %w", path, err)
	}
	defer resp.Body.Close()
	return decode[T](path, resp)
}

func decode[T any](path string, resp *http.Response) (T, error) {
	var out T
	if resp.StatusCode != http.StatusOK {
		start, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return out, fmt.Errorf("ollama %s: %s: %s", path, resp.Status, strings.TrimSpace(string(start)))
	}
	if err := json.UnmarshalRead(resp.Body, &out); err != nil {
		return out, fmt.Errorf("ollama %s: reading the response: %w", path, err)
	}
	return out, nil
}
