package ollama

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// recordingServer answers every request with reply and keeps the last request.
type recordingServer struct {
	path   string
	auth   string
	body   string
	status int
	reply  string
}

func (s *recordingServer) start(t *testing.T) Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.path, s.auth, s.body = r.URL.Path, r.Header.Get("Authorization"), string(body)
		w.WriteHeader(s.status)
		io.WriteString(w, s.reply)
	}))
	t.Cleanup(server.Close)
	return NewClient(server.URL+"/", "test-key", server.Client())
}

func TestChatSendsToolsAndReadsToolCalls(t *testing.T) {
	s := &recordingServer{status: 200, reply: `{"message":{"role":"assistant","content":"","thinking":"x",
		"tool_calls":[{"function":{"name":"web_search","arguments":{"query":"feriados"}}}]},"done":true}`}
	tools := []Tool{{Type: "function", Function: Function{Name: "web_search", Parameters: []byte(`{"type":"object"}`)}}}
	reply, err := s.start(t).Chat(t.Context(), "gpt-oss:120b", []Message{{Role: "user", Content: "hi"}}, tools)
	if err != nil {
		t.Fatal(err)
	}
	if call := reply.ToolCalls[0].Function; call.Name != "web_search" || string(call.Arguments) != `{"query":"feriados"}` {
		t.Errorf("tool call = %s %s", call.Name, call.Arguments)
	}
	want := `{"model":"gpt-oss:120b","messages":[{"role":"user","content":"hi"}],` +
		`"tools":[{"type":"function","function":{"name":"web_search","description":"","parameters":{"type":"object"}}}],"stream":false}`
	if s.path != "/api/chat" || s.auth != "Bearer test-key" || s.body != want {
		t.Errorf("request %s %q\n%s\nwant\n%s", s.path, s.auth, s.body, want)
	}
}

func TestChatJSONSendsTheSchemaAsFormat(t *testing.T) {
	s := &recordingServer{status: 200, reply: `{"message":{"role":"assistant","content":"{\"holidays\":[]}"}}`}
	content, err := s.start(t).ChatJSON(t.Context(), "glm-5.4", []Message{{Role: "user", Content: "answer"}}, []byte(`{"type":"object"}`))
	if err != nil || content != `{"holidays":[]}` {
		t.Fatalf("ChatJSON = %q, %v", content, err)
	}
	want := `{"model":"glm-5.4","messages":[{"role":"user","content":"answer"}],"format":{"type":"object"},"stream":false}`
	if s.body != want {
		t.Errorf("request body\n%s\nwant\n%s", s.body, want)
	}
}

func TestWebSearch(t *testing.T) {
	s := &recordingServer{status: 200, reply: `{"results":[{"title":"Feriados","url":"https://example.com/f","content":"25 de janeiro"}]}`}
	results, err := s.start(t).WebSearch(t.Context(), "feriados municipais", 3)
	if err != nil || len(results) != 1 || results[0].URL != "https://example.com/f" {
		t.Fatalf("WebSearch = %+v, %v", results, err)
	}
	if s.path != "/api/web_search" || s.body != `{"query":"feriados municipais","max_results":3}` {
		t.Errorf("request %s %s", s.path, s.body)
	}
}

func TestWebFetch(t *testing.T) {
	s := &recordingServer{status: 200, reply: `{"title":"Lei","content":"Art. 1º","links":["https://example.com/a"]}`}
	page, err := s.start(t).WebFetch(t.Context(), "https://example.com/lei")
	if err != nil || page.Title != "Lei" || page.Content != "Art. 1º" || len(page.Links) != 1 {
		t.Fatalf("WebFetch = %+v, %v", page, err)
	}
	if s.path != "/api/web_fetch" || s.body != `{"url":"https://example.com/lei"}` {
		t.Errorf("request %s %s", s.path, s.body)
	}
}

func TestErrorStatusShowsTheResponse(t *testing.T) {
	s := &recordingServer{status: 401, reply: `{"error":"unauthorized"}` + "\n"}
	_, err := s.start(t).WebFetch(t.Context(), "https://example.com")
	want := `ollama /api/web_fetch: 401 Unauthorized: {"error":"unauthorized"}`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestBadJSONIsAnError(t *testing.T) {
	s := &recordingServer{status: 200, reply: `{"message":`}
	_, err := s.start(t).Chat(t.Context(), "m", nil, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "ollama /api/chat: reading the response: ") {
		t.Errorf("error = %v", err)
	}
}

func TestToolMessagesCarryTheToolName(t *testing.T) {
	got, err := json.Marshal(Message{Role: "tool", Content: "results", ToolName: "web_search"})
	if err != nil || string(got) != `{"role":"tool","content":"results","tool_name":"web_search"}` {
		t.Errorf("Marshal = %s, %v", got, err)
	}
}
