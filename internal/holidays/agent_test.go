package holidays

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"reporter/internal/ollama"
)

// chatSeen is one chat request the fake received.
type chatSeen struct {
	Messages []ollama.Message `json:"messages"`
	Tools    []ollama.Tool    `json:"tools"`
	Format   jsontext.Value   `json:"format"`
}

// scriptedOllama is a fake Ollama Cloud. Research chats get the next scripted
// reply (the last one repeats). The answer chat, the one with a format, gets
// answer as its content. Searches and page reads get canned results.
type scriptedOllama struct {
	mu        sync.Mutex
	replies   []string
	answer    string
	chats     []chatSeen
	searches  int
	fetches   int
	chatError int
}

func (f *scriptedOllama) client(t *testing.T) ollama.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(server.Close)
	return ollama.NewClient(server.URL, "test-key", server.Client())
}

func (f *scriptedOllama) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.URL.Path {
	case "/api/chat":
		f.chat(w, r)
	case "/api/web_search":
		f.searches++
		io.WriteString(w, `{"results":[{"title":"Feriados de Cidade Exemplo","url":"https://example.com/lei","content":"8 de setembro"}]}`)
	case "/api/web_fetch":
		f.fetches++
		io.WriteString(w, `{"title":"Lei municipal","content":"Art. 1º É feriado municipal o dia 8 de setembro.","links":[]}`)
	}
}

func (f *scriptedOllama) chat(w http.ResponseWriter, r *http.Request) {
	if f.chatError != 0 {
		w.WriteHeader(f.chatError)
		io.WriteString(w, `{"error":"unauthorized"}`)
		return
	}
	var seen chatSeen
	json.UnmarshalRead(r.Body, &seen)
	f.chats = append(f.chats, seen)
	if len(seen.Format) > 0 {
		content, _ := json.Marshal(f.answer)
		fmt.Fprintf(w, `{"message":{"role":"assistant","content":%s}}`, content)
		return
	}
	research := len(f.chats)
	fmt.Fprintf(w, `{"message":%s}`, f.replies[min(research, len(f.replies))-1])
}

// research returns the chats that offered tools, without the final answer.
func (f *scriptedOllama) research() []chatSeen {
	return f.chats[:len(f.chats)-1]
}

func (f *scriptedOllama) final() chatSeen {
	return f.chats[len(f.chats)-1]
}

func toolCall(name, arguments string) string {
	return fmt.Sprintf(`{"role":"assistant","content":"","tool_calls":[{"function":{"name":%q,"arguments":%s}}]}`, name, arguments)
}

const doneResearching = `{"role":"assistant","content":"I have read the municipal law."}`

const graçaAnswer = `{"holidays":[{"date":"2026-09-08","name":"Nossa Senhora da Graça","scope":"city","kind":"holiday","source_url":"https://example.com/lei"}]}`

func TestAgentResearchesThenAnswersInJSON(t *testing.T) {
	fake := &scriptedOllama{answer: graçaAnswer, replies: []string{
		toolCall("web_search", `{"query":"feriados municipais Cidade Exemplo 2026"}`),
		toolCall("web_fetch", `{"url":"https://example.com/lei"}`),
		doneResearching,
	}}
	var progress strings.Builder
	got, err := NewOllamaAgent(fake.client(t), "glm-5.4", &progress).Fetch(t.Context(), 2026, "RS", "Cidade Exemplo")
	if err != nil {
		t.Fatal(err)
	}
	want := Candidate{Date: "2026-09-08", Name: "Nossa Senhora da Graça", Scope: "city", Kind: "holiday", SourceURL: "https://example.com/lei"}
	if len(got) != 1 || got[0] != want {
		t.Errorf("Fetch = %+v, want [%+v]", got, want)
	}
	if len(fake.chats) != 4 || len(fake.research()[0].Tools) != 2 {
		t.Errorf("%d chats, first with %d tools; want 3 research chats with 2 tools, then the answer", len(fake.chats), len(fake.research()[0].Tools))
	}
	if want := "  searching: feriados municipais Cidade Exemplo 2026\n  reading: https://example.com/lei\n"; progress.String() != want {
		t.Errorf("progress = %q, want %q", progress.String(), want)
	}
}

func TestTheAnswerHasNoToolsAndForcesTheSchema(t *testing.T) {
	fake := &scriptedOllama{answer: `{"holidays":[]}`, replies: []string{doneResearching}}
	if _, err := NewOllamaAgent(fake.client(t), "glm-5.4", io.Discard).Fetch(t.Context(), 2026, "RS", "Cidade Exemplo"); err != nil {
		t.Fatal(err)
	}
	final := fake.final()
	schema := jsontext.Value(slices.Clone(answerSchema))
	if err := schema.Compact(); err != nil {
		t.Fatal(err)
	}
	if len(final.Tools) != 0 || string(final.Format) != string(schema) {
		t.Errorf("answer request has %d tools and format %s; want no tools and the holidays schema", len(final.Tools), final.Format)
	}
	if last := final.Messages[len(final.Messages)-1]; last.Role != "user" || last.Content != answerPrompt {
		t.Errorf("answer request ends with %+v, want the answer prompt", last)
	}
}

func TestAgentAnswersWhenResearchRunsOutOfRounds(t *testing.T) {
	// Regression: in a live run the model kept searching until the rounds ran
	// out and never answered. The answer step comes after research either way.
	fake := &scriptedOllama{answer: graçaAnswer, replies: []string{toolCall("web_search", `{"query":"feriados"}`)}}
	got, err := NewOllamaAgent(fake.client(t), "m", io.Discard).Fetch(t.Context(), 2026, "RS", "Cidade Exemplo")
	if err != nil || len(got) != 1 {
		t.Fatalf("Fetch = %+v, %v", got, err)
	}
	if len(fake.research()) != maxResearchRounds || fake.searches != maxSearches {
		t.Errorf("%d research rounds and %d searches, want %d and %d", len(fake.research()), fake.searches, maxResearchRounds, maxSearches)
	}
	lastTool := fake.final().Messages[len(fake.final().Messages)-2]
	if !strings.HasPrefix(lastTool.Content, "Search limit reached.") {
		t.Errorf("last tool result = %q, want the search limit", lastTool.Content)
	}
}

func TestAgentRejectsAnAnswerThatIsNotJSON(t *testing.T) {
	fake := &scriptedOllama{answer: "Here are the holidays: 08/09", replies: []string{doneResearching}}
	_, err := NewOllamaAgent(fake.client(t), "m", io.Discard).Fetch(t.Context(), 2026, "RS", "Cidade Exemplo")
	if err == nil || !strings.HasPrefix(err.Error(), "RS/Cidade Exemplo: the answer is not the holidays JSON") {
		t.Errorf("error = %v", err)
	}
}

func TestParseAnswerTakesTheShapesModelsSend(t *testing.T) {
	entry := `{"date":"2026-09-08","name":"Nossa Senhora da Luz","scope":"city","kind":"holiday","source_url":"https://example.com/lei"}`
	tests := map[string]string{
		"object":       `{"holidays":[` + entry + `]}`,
		"bare array":   `[` + entry + `]`,
		"fenced array": "```json\n[" + entry + "]\n```\n\nNotes on what I found: ...",
		"text first":   "Here is the list:\n{\"holidays\":[" + entry + "]}",
	}
	for name, content := range tests {
		got, err := parseAnswer(content)
		if err != nil || len(got) != 1 || got[0].Name != "Nossa Senhora da Luz" {
			t.Errorf("%s: parseAnswer = %+v, %v", name, got, err)
		}
	}
	if _, err := parseAnswer("I found no holidays."); err == nil {
		t.Error("parseAnswer accepted text with no JSON")
	}
}

func TestFirstMessagesNameThePlaceAndTheNationalDates(t *testing.T) {
	user := firstMessages(2026, "RS", "Cidade Exemplo")[1].Content
	for _, want := range []string{"Year: 2026. State: RS. City: Cidade Exemplo.", "07/09 Dia da Independência"} {
		if !strings.Contains(user, want) {
			t.Errorf("user message is missing %q:\n%s", want, user)
		}
	}
}

func TestAgentFailsLoudWhenChatFails(t *testing.T) {
	fake := &scriptedOllama{chatError: http.StatusUnauthorized}
	_, err := NewOllamaAgent(fake.client(t), "m", io.Discard).Fetch(t.Context(), 2026, "RS", "Cidade Exemplo")
	if want := `RS/Cidade Exemplo: ollama /api/chat: 401 Unauthorized: {"error":"unauthorized"}`; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestTruncateKeepsWholeCharacters(t *testing.T) {
	got := truncate(strings.Repeat("a", maxToolText-1) + "çç")
	if !strings.HasSuffix(got, "a\n[cut: the page goes on]") {
		t.Errorf("truncate ends with %q, want the half ç dropped", got[len(got)-30:])
	}
}
