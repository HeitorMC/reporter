package intake

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/ollama"
)

// Reader reads text the grammar couldn't.
type Reader interface {
	Read(ctx context.Context, text string, team []config.Worker, today time.Time) (Result, error)
}

// chatClient is the part of the Ollama client the model reader uses.
type chatClient interface {
	ChatJSON(ctx context.Context, model string, messages []ollama.Message, schema jsontext.Value) (string, error)
}

// ModelReader asks a language model to read the text into the same Result
// the grammar returns. Its answer is checked like a person's typing: names
// are matched against the team, and the store validates everything before a
// person confirms it.
type ModelReader struct {
	client chatClient
	model  string
}

// NewModelReader makes a reader that asks model through client.
func NewModelReader(client chatClient, model string) ModelReader {
	return ModelReader{client: client, model: model}
}

// Read sends the text with the team and today's date and reads the answer.
func (m ModelReader) Read(ctx context.Context, text string, team []config.Worker, today time.Time) (Result, error) {
	messages := []ollama.Message{
		{Role: "system", Content: systemPrompt(team, today)},
		{Role: "user", Content: text},
	}
	content, err := m.client.ChatJSON(ctx, m.model, messages, answerSchema)
	if err != nil {
		return Result{}, fmt.Errorf("%s: %w", m.model, err)
	}
	return readAnswer(content, team, m.model)
}

func systemPrompt(team []config.Worker, today time.Time) string {
	var members []string
	for _, w := range team {
		members = append(members, fmt.Sprintf("%s (%s, %s)", w.Name, w.City, w.State))
	}
	return fmt.Sprintf(`You turn a note about a team into JSON. Today is %s. The team is: %s.
Answer only with {"workers": [{"name", "state", "city", "start", "end"}], "time_off": [{"worker", "from", "to", "label"}]}.
workers are people the note adds to the team; state is a two-letter Brazilian state code, like "SP"; start and end are the first and last day on the team when the note says them, else "".
time_off are days off; worker is the full name of a team member or of a worker the note adds; "everyone" means the whole team.
Dates are YYYY-MM-DD; from and to are equal for one day. label is "PTO" unless the note says vacation ("Vacation") or sick ("Sick leave").
Leave out anything the note doesn't say. Don't guess a state or a date.`, today.Format(time.DateOnly), strings.Join(members, "; "))
}

var answerSchema = jsontext.Value(`{"type":"object","required":["workers","time_off"],"properties":{
"workers":{"type":"array","items":{"type":"object","required":["name","state","city"],"properties":{"name":{"type":"string"},"state":{"type":"string"},"city":{"type":"string"},"start":{"type":"string"},"end":{"type":"string"}}}},
"time_off":{"type":"array","items":{"type":"object","required":["worker","from","to","label"],"properties":{"worker":{"type":"string"},"from":{"type":"string"},"to":{"type":"string"},"label":{"type":"string"}}}}}}`)

type modelAnswer struct {
	Workers []struct {
		Name  string `json:"name"`
		State string `json:"state"`
		City  string `json:"city"`
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"workers"`
	TimeOff []struct {
		Worker string `json:"worker"`
		From   string `json:"from"`
		To     string `json:"to"`
		Label  string `json:"label"`
	} `json:"time_off"`
}

func readAnswer(content string, team []config.Worker, model string) (Result, error) {
	value, err := ollama.FirstJSONValue(content)
	if err != nil {
		return Result{}, fmt.Errorf("%s answered without JSON: %w", model, err)
	}
	var answer modelAnswer
	if err := json.Unmarshal(value, &answer); err != nil {
		return Result{}, fmt.Errorf("%s answered JSON of another shape: %w", model, err)
	}
	r := Result{ReadBy: model}
	for _, w := range answer.Workers {
		r.addModelWorker(w.Name, w.State, w.City, w.Start, w.End)
	}
	known := slices.Concat(team, r.Workers)
	for _, e := range answer.TimeOff {
		r.addModelTimeOff(e.Worker, e.From, e.To, e.Label, known)
	}
	return r, nil
}

func (r *Result) addModelTimeOff(name, from, to, label string, known []config.Worker) {
	part := fmt.Sprintf("%s %s to %s", name, from, to)
	start, errFrom := calendar.ParseDate(from)
	end, errTo := calendar.ParseDate(to)
	if errFrom != nil || errTo != nil {
		r.Problems = append(r.Problems, Problem{Part: part, Reason: "the model gave a date that isn't YYYY-MM-DD"})
		return
	}
	who, err := modelPeople(name, known, start, end)
	if err != nil {
		r.Problems = append(r.Problems, Problem{Part: part, Reason: err.Error()})
		return
	}
	for _, w := range who {
		r.TimeOff = append(r.TimeOff, config.TimeOffEntry{Worker: w.Name, From: start, To: end, Label: cmp.Or(strings.TrimSpace(label), config.DefaultTimeOffLabel)})
	}
}

// modelPeople matches a name from the model's answer the way typed names are
// matched, so "everyone" and a first name work too.
func modelPeople(name string, known []config.Worker, from, to time.Time) ([]config.Worker, error) {
	tokens := tokenize(name)
	if len(tokens) == 1 && isAny(tokens[0], everyoneWords...) {
		return onTeam(known, from, to), nil
	}
	if len(tokens) == 0 {
		return nil, errors.New("the model left the worker empty")
	}
	w, width, err := matchWorker(tokens, known)
	if err != nil {
		return nil, err
	}
	if width == 0 {
		return nil, fmt.Errorf("the model named %q, who isn't on the team", name)
	}
	return []config.Worker{w}, nil
}

// addModelWorker adds a worker from the model's answer, with the first and
// last day on the team when the model gave them.
func (r *Result) addModelWorker(name, state, city, start, end string) {
	w := config.Worker{Name: name, State: strings.ToUpper(state), City: city}
	var err error
	if w.Start, err = optionalModelDate(start); err == nil {
		w.End, err = optionalModelDate(end)
	}
	if err != nil {
		r.Problems = append(r.Problems, Problem{Part: name, Reason: "the model gave a start or end that isn't YYYY-MM-DD"})
		return
	}
	r.Workers = append(r.Workers, w)
}

func optionalModelDate(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, nil
	}
	return calendar.ParseDate(strings.TrimSpace(value))
}
