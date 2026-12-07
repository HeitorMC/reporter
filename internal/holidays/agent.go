package holidays

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"

	"reporter/internal/ollama"
)

// Fetcher finds the state and city holidays of one place in one year.
type Fetcher interface {
	Fetch(ctx context.Context, year int, state, city string) ([]Candidate, error)
}

// ollamaAPI is the part of ollama.Client the agent uses.
type ollamaAPI interface {
	Chat(ctx context.Context, model string, messages []ollama.Message, tools []ollama.Tool) (ollama.Message, error)
	ChatJSON(ctx context.Context, model string, messages []ollama.Message, schema jsontext.Value) (string, error)
	WebSearch(ctx context.Context, query string, maxResults int) ([]ollama.SearchResult, error)
	WebFetch(ctx context.Context, url string) (ollama.Page, error)
}

// Limits on one place's research, so a model that keeps searching can't run
// up the bill. Searches and page reads are what take time and tokens.
const (
	maxResearchRounds = 7
	maxSearches       = 5
	maxFetches        = 5
	resultsPerSearch  = 5
	maxToolText       = 6000
)

// OllamaAgent fetches holidays in two steps: the model researches with web
// search and page reads, then answers in JSON that Ollama forces to follow the
// holidays schema (202612061439-research-with-tools-then-answer-in-forced-json).
type OllamaAgent struct {
	api      ollamaAPI
	model    string
	progress io.Writer
}

// NewOllamaAgent makes an agent that reports each search and page it reads to progress.
func NewOllamaAgent(api ollamaAPI, model string, progress io.Writer) OllamaAgent {
	return OllamaAgent{api: api, model: model, progress: progress}
}

// Fetch researches one place and returns the model's answer, unchecked.
func (a OllamaAgent) Fetch(ctx context.Context, year int, state, city string) ([]Candidate, error) {
	s := &agentSession{agent: a, messages: firstMessages(year, state, city)}
	if err := s.research(ctx); err != nil {
		return nil, fmt.Errorf("%s/%s: %w", state, city, err)
	}
	candidates, err := s.answer(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s/%s: %w", state, city, err)
	}
	return candidates, nil
}

// agentSession is one place's conversation and how much of the budget it used.
type agentSession struct {
	agent    OllamaAgent
	messages []ollama.Message
	searches int
	fetches  int
}

// research lets the model search and read until it stops asking for tools,
// or the rounds run out. Either way, answer comes next.
func (s *agentSession) research(ctx context.Context) error {
	for range maxResearchRounds {
		reply, err := s.agent.api.Chat(ctx, s.agent.model, s.messages, researchTools)
		if err != nil {
			return err
		}
		s.messages = append(s.messages, reply)
		if len(reply.ToolCalls) == 0 {
			return nil
		}
		for _, call := range reply.ToolCalls {
			s.reply(call, s.runTool(ctx, call))
		}
	}
	return nil
}

// answer asks for the list with no tools, in the holidays schema.
func (s *agentSession) answer(ctx context.Context) ([]Candidate, error) {
	messages := append(s.messages, ollama.Message{Role: "user", Content: answerPrompt})
	content, err := s.agent.api.ChatJSON(ctx, s.agent.model, messages, answerSchema)
	if err != nil {
		return nil, err
	}
	candidates, err := parseAnswer(content)
	if err != nil {
		return nil, fmt.Errorf("the answer is not the holidays JSON (%v): %.200q", err, content)
	}
	return candidates, nil
}

// parseAnswer reads {"holidays": [...]} or a bare [...], inside a Markdown
// code fence or not. Ollama doesn't enforce format for every model: glm-5.4
// answered with a fenced bare array in a live run. Accept checks every entry.
func parseAnswer(content string) ([]Candidate, error) {
	start := strings.IndexAny(content, "{[")
	if start < 0 {
		return nil, errors.New("no JSON object or array")
	}
	dec := jsontext.NewDecoder(strings.NewReader(content[start:]))
	value, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	if value.Kind() == '[' {
		var candidates []Candidate
		err := json.Unmarshal(value, &candidates)
		return candidates, err
	}
	var wrapped struct {
		Holidays []Candidate `json:"holidays"`
	}
	err = json.Unmarshal(value, &wrapped)
	return wrapped.Holidays, err
}

func (s *agentSession) reply(call ollama.ToolCall, content string) {
	s.messages = append(s.messages, ollama.Message{Role: "tool", ToolName: call.Function.Name, Content: truncate(content)})
}

func truncate(s string) string {
	if len(s) <= maxToolText {
		return s
	}
	// Cutting by bytes can split a character; ToValidUTF8 drops the broken end.
	return strings.ToValidUTF8(s[:maxToolText], "") + "\n[cut: the page goes on]"
}
