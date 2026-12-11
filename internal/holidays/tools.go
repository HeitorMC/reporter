package holidays

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/ollama"
)

var researchTools = []ollama.Tool{
	{Type: "function", Function: ollama.Function{
		Name:        "web_search",
		Description: "Search the web. Returns titles, URLs and short excerpts.",
		Parameters:  []byte(`{"type":"object","properties":{"query":{"type":"string","description":"What to search for, in Portuguese works best"}},"required":["query"]}`),
	}},
	{Type: "function", Function: ollama.Function{
		Name:        "web_fetch",
		Description: "Read a web page as text. Read the page that declares a holiday before listing it.",
		Parameters:  []byte(`{"type":"object","properties":{"url":{"type":"string","description":"The page to read"}},"required":["url"]}`),
	}},
}

// answerSchema is what Ollama forces the final answer to follow. kind allows
// ponto_facultativo so the model can label a decree day honestly; Accept drops
// those (202612061441-fetch-only-holidays-set-by-law).
var answerSchema = []byte(`{"type":"object","required":["holidays"],"properties":{"holidays":{"type":"array","items":{
	"type":"object","required":["date","name","scope","kind","source_url"],"properties":{
	"date":{"type":"string","pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}$"},
	"name":{"type":"string"},
	"scope":{"type":"string","enum":["state","city"]},
	"kind":{"type":"string","enum":["holiday","ponto_facultativo"]},
	"source_url":{"type":"string"}}}}}}`)

const systemPrompt = `You research Brazilian holidays for an hours report. For one place and one year, find:
- the holidays set by the state's law;
- the holidays set by the city's law.
Leave out national holidays: the report already counts them. Leave out days off that a government declares only by decree, like pontos facultativos and bridge days for public employees.
Read the page that declares each holiday with web_fetch. Prefer official sources: the prefeitura, the câmara municipal, the state government, the Diário Oficial, leismunicipais.com.br.
Stop calling tools once you have read your sources.`

const answerPrompt = `Now list every state and city holiday set by law that you found for this place and year.
Reply with only this JSON object, every field filled, and nothing else:
{"holidays":[{"date":"YYYY-MM-DD","name":"the holiday's name","scope":"state or city","kind":"holiday","source_url":"https://the page you read"}]}
date is in the requested year. kind is holiday, or ponto_facultativo when the source declares the day only by decree.
Use {"holidays":[]} if you found none.`

func firstMessages(year int, state, city string) []ollama.Message {
	var national []string
	for _, d := range calendar.National(year) {
		national = append(national, d.Date.Format("02/01")+" "+d.Name)
	}
	request := fmt.Sprintf("Year: %d. State: %s. City: %s.\nList the holidays set by the state law of %s and by the municipal law of %s in %d.\nNational dates to leave out: %s.",
		year, state, city, state, city, year, strings.Join(national, ", "))
	return []ollama.Message{{Role: "system", Content: systemPrompt}, {Role: "user", Content: request}}
}

// runTool runs a search or page fetch within the session's budget. Failures
// go back to the model as text: a dead link is normal, and the model can try
// another page. A wrong API key also breaks the next chat call, which fails loud.
func (s *agentSession) runTool(ctx context.Context, call ollama.ToolCall) string {
	var args struct {
		Query string `json:"query"`
		URL   string `json:"url"`
	}
	if err := json.Unmarshal(call.Function.Arguments, &args); err != nil {
		return fmt.Sprintf("Bad arguments for %s: %v", call.Function.Name, err)
	}
	switch call.Function.Name {
	case "web_search":
		return s.search(ctx, args.Query)
	case "web_fetch":
		return s.fetch(ctx, args.URL)
	}
	return fmt.Sprintf("There is no tool named %q. Use web_search or web_fetch.", call.Function.Name)
}

func (s *agentSession) search(ctx context.Context, query string) string {
	if len(s.record.Searches) >= maxSearches {
		return "Search limit reached. Read the pages you found, then stop calling tools."
	}
	s.record.Searches = append(s.record.Searches, query)
	s.progressf("  searching: %s\n", query)
	results, err := s.agent.api.WebSearch(ctx, query, resultsPerSearch)
	if err != nil {
		return "Search failed: " + err.Error()
	}
	var out strings.Builder
	for _, r := range results {
		fmt.Fprintf(&out, "%s\n%s\n%s\n\n", r.Title, r.URL, r.Content)
	}
	return out.String()
}

func (s *agentSession) fetch(ctx context.Context, url string) string {
	if len(s.record.PagesRead) >= maxFetches {
		return "Page limit reached. Stop calling tools; you'll be asked for the list next."
	}
	s.record.PagesRead = append(s.record.PagesRead, url)
	s.progressf("  reading: %s\n", url)
	page, err := s.agent.api.WebFetch(ctx, url)
	if err != nil {
		return "Could not read the page: " + err.Error()
	}
	return page.Title + "\n\n" + page.Content
}

func (s *agentSession) progressf(format string, args ...any) {
	fmt.Fprintf(s.agent.progress, format, args...)
}
