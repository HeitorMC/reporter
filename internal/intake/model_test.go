package intake

import (
	"context"
	"encoding/json/jsontext"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/ollama"
)

// fakeChat answers every ChatJSON call with reply and records what it got.
type fakeChat struct {
	reply    string
	model    string
	messages []ollama.Message
}

func (f *fakeChat) ChatJSON(_ context.Context, model string, messages []ollama.Message, _ jsontext.Value) (string, error) {
	f.model, f.messages = model, messages
	return f.reply, nil
}

func TestModelReaderReadsAFencedAnswer(t *testing.T) {
	chat := &fakeChat{reply: "Here you go:\n```json\n" + `{"workers":[{"name":"Bia Nunes","state":"rn","city":"Natal"}],
"time_off":[{"worker":"Ryan Lemes","from":"2026-12-08","to":"2026-12-08","label":""},
{"worker":"everyone","from":"2026-12-23","to":"2027-01-03","label":"Vacation"},
{"worker":"bia","from":"2027-01-11","to":"2027-01-12","label":"PTO"}]}` + "\n```"}
	r, err := NewModelReader(chat, "glm-5.4").Read(t.Context(), "some note", team, today)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"worker Bia Nunes, Natal, RN", "PTO Ryan Lemes 2026-12-08 2026-12-08",
		"Vacation Alexandre Karpinski 2026-12-23 2027-01-03", "Vacation Heitor Cardozo 2026-12-23 2027-01-03",
		"Vacation Ryan Lemes 2026-12-23 2027-01-03", "Vacation Tiago Bonatti 2026-12-23 2027-01-03",
		"Vacation Bia Nunes 2026-12-23 2027-01-03", "PTO Bia Nunes 2027-01-11 2027-01-12"}
	if got := lines(r); !slices.Equal(got, want) {
		t.Errorf("Read =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if r.ReadBy != "glm-5.4" || chat.model != "glm-5.4" {
		t.Errorf("ReadBy %q, model %q", r.ReadBy, chat.model)
	}
}

func TestModelReaderSendsTheTeamAndToday(t *testing.T) {
	chat := &fakeChat{reply: `{"workers":[],"time_off":[]}`}
	if _, err := NewModelReader(chat, "m").Read(t.Context(), "ryan off tomorrow", team, today); err != nil {
		t.Fatal(err)
	}
	system := chat.messages[0].Content
	for _, want := range []string{"Today is 2026-12-09", "Ryan Lemes (Belo Horizonte, MG)"} {
		if !strings.Contains(system, want) {
			t.Errorf("system prompt is missing %q:\n%s", want, system)
		}
	}
	if chat.messages[1].Content != "ryan off tomorrow" {
		t.Errorf("user message = %q", chat.messages[1].Content)
	}
}

func TestModelReaderReportsWhatItCantUse(t *testing.T) {
	chat := &fakeChat{reply: `{"workers":[],"time_off":[{"worker":"Bob","from":"2026-12-04","to":"2026-12-04","label":"PTO"},{"worker":"Ryan Lemes","from":"04/12","to":"04/12","label":"PTO"}]}`}
	r, err := NewModelReader(chat, "m").Read(t.Context(), "x", team, today)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`problem "Bob 2026-12-04 to 2026-12-04": the model named "Bob", who isn't on the team`,
		`problem "Ryan Lemes 04/12 to 04/12": the model gave a date that isn't YYYY-MM-DD`}
	if got := lines(r); !slices.Equal(got, want) {
		t.Errorf("Read = %q, want %q", got, want)
	}
}

func TestModelReaderRejectsAnAnswerWithoutJSON(t *testing.T) {
	chat := &fakeChat{reply: "I can't help with that."}
	_, err := NewModelReader(chat, "m").Read(t.Context(), "x", team, today)
	if want := "m answered without JSON: no JSON object or array"; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestModelReaderKeepsANewWorkersStartAndEnd(t *testing.T) {
	chat := &fakeChat{reply: `{"workers":[{"name":"Bia","state":"pe","city":"Recife","start":"2027-01-04","end":""}],"time_off":[]}`}
	r, err := NewModelReader(chat, "m").Read(t.Context(), "x", team, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Workers) != 1 || r.Workers[0].Start.Format(time.DateOnly) != "2027-01-04" || !r.Workers[0].End.IsZero() || r.Workers[0].State != "PE" {
		t.Errorf("Workers = %+v", r.Workers)
	}
	if !strings.Contains(chat.messages[0].Content, `"start", "end"`) {
		t.Errorf("the prompt doesn't ask for start and end:\n%s", chat.messages[0].Content)
	}
}

func TestModelReaderReportsABadStart(t *testing.T) {
	chat := &fakeChat{reply: `{"workers":[{"name":"Bia","state":"PE","city":"Recife","start":"04/01/2027"}],"time_off":[]}`}
	r, err := NewModelReader(chat, "m").Read(t.Context(), "x", team, today)
	if err != nil {
		t.Fatal(err)
	}
	if got := lines(r); !slices.Equal(got, []string{`problem "Bia": the model gave a start or end that isn't YYYY-MM-DD`}) {
		t.Errorf("Read = %q", got)
	}
}
