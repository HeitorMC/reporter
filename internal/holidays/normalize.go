package holidays

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"time"

	"reporter/internal/calendar"
)

// Answer is the model's final answer for one place: the content exactly as
// sent, and one Entry per holiday in it. Research says how the model got
// there; Normalize leaves it empty and the agent fills it in.
type Answer struct {
	Research Research `json:"research"`
	Content  string   `json:"content"`
	Entries  []Entry  `json:"entries"`
}

// Research is what the model did before answering: chat rounds, the searches
// it ran and the pages it read. Calls refused for being over the limits
// aren't listed.
type Research struct {
	Rounds    int      `json:"rounds"`
	Searches  []string `json:"searches"`
	PagesRead []string `json:"pages_read"`
}

// Entry is one holiday from an answer: the JSON the model sent, the fields
// normalized to the shape the checks expect, and what normalizing changed.
type Entry struct {
	Raw        jsontext.Value `json:"raw,omitzero"`
	Normalized Candidate      `json:"normalized"`
	Changes    []string       `json:"changes,omitempty"`
}

// Normalize reads an answer in any of the shapes models send: an object with a
// "holidays" or "feriados" list, or a bare list, in a Markdown fence or not,
// with field names and values in English or Portuguese. year fills in dates
// written without one. Fields it can't map stay empty for Accept to reject.
func Normalize(content string, year int) (Answer, error) {
	value, err := firstJSONValue(content)
	if err != nil {
		return Answer{}, err
	}
	items, err := holidayList(value)
	if err != nil {
		return Answer{}, err
	}
	answer := Answer{Content: content, Entries: make([]Entry, 0, len(items))}
	for _, item := range items {
		answer.Entries = append(answer.Entries, normalizeEntry(item, year))
	}
	return answer, nil
}

func firstJSONValue(content string) (jsontext.Value, error) {
	start := strings.IndexAny(content, "{[")
	if start < 0 {
		return nil, errors.New("no JSON object or array")
	}
	return jsontext.NewDecoder(strings.NewReader(content[start:])).ReadValue()
}

// holidayList returns the list's items: the value itself when it's an array,
// or the first array under a "holidays" or "feriados" key.
func holidayList(value jsontext.Value) ([]jsontext.Value, error) {
	var items []jsontext.Value
	if value.Kind() == '[' {
		err := json.Unmarshal(value, &items)
		return items, err
	}
	var object map[string]jsontext.Value
	if err := json.Unmarshal(value, &object); err != nil {
		return nil, err
	}
	list, ok := lookupField(object, "holidays", "feriados")
	if !ok || list.Kind() != '[' {
		return nil, errors.New(`no "holidays" list in the answer`)
	}
	err := json.Unmarshal(list, &items)
	return items, err
}

func normalizeEntry(raw jsontext.Value, year int) Entry {
	e := Entry{Raw: raw}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(raw, &fields); err != nil {
		e.Changes = append(e.Changes, "not a JSON object: "+err.Error())
		return e
	}
	typeHint := stringField(fields, "type", "tipo", "category", "categoria")
	e.Normalized = Candidate{
		Date:      e.date(e.text(fields, "date", "date", "data", "day", "dia"), year),
		Name:      cleanText(e.text(fields, "name", "name", "nome", "description", "descricao", "descrição", "title", "titulo")),
		Scope:     e.label("scope", e.text(fields, "scope", "scope", "esfera", "level", "nivel"), typeHint, scopeOf),
		Kind:      e.label("kind", e.text(fields, "kind", "kind"), typeHint, kindOf),
		SourceURL: e.text(fields, "source_url", "source_url", "source", "url", "fonte", "link"),
	}
	return e
}

// text returns the first of aliases present as a string, case-insensitive,
// and records it when the model used a name other than canonical.
func (e *Entry) text(fields map[string]jsontext.Value, canonical string, aliases ...string) string {
	for _, alias := range aliases {
		s, ok := stringValue(fields, alias)
		if !ok {
			continue
		}
		if alias != canonical {
			e.Changes = append(e.Changes, fmt.Sprintf("%s from %q", canonical, alias))
		}
		return s
	}
	return ""
}

// stringField returns the first of aliases present as a string, without
// recording anything: for hints that aren't output fields, like "type".
func stringField(fields map[string]jsontext.Value, aliases ...string) string {
	for _, alias := range aliases {
		if s, ok := stringValue(fields, alias); ok {
			return s
		}
	}
	return ""
}

func stringValue(fields map[string]jsontext.Value, name string) (string, bool) {
	value, ok := lookupField(fields, name)
	var s string
	if !ok || json.Unmarshal(value, &s) != nil {
		return "", false
	}
	return strings.TrimSpace(s), true
}

// lookupField finds the first of names among the keys, case-insensitive.
// Names are tried in order, so the result doesn't depend on map order.
func lookupField(fields map[string]jsontext.Value, names ...string) (jsontext.Value, bool) {
	for _, name := range names {
		for key, value := range fields {
			if strings.EqualFold(key, name) {
				return value, true
			}
		}
	}
	return nil, false
}

// date turns DD/MM/YYYY, D/M/YYYY and DD/MM into YYYY-MM-DD. Day comes first,
// the Brazilian order. Anything else is left as sent, for Accept to reject.
func (e *Entry) date(s string, year int) string {
	for _, layout := range []string{time.DateOnly, "02/01/2006", "2/1/2006", "02/01", "2/1"} {
		d, err := time.Parse(layout, s)
		if err != nil {
			continue
		}
		if !strings.Contains(layout, "2006") {
			d = calendar.Date(year, d.Month(), d.Day())
		}
		if d.Day() != dayOf(s, layout) {
			return s // like 29/02 in a year that has no 29/02
		}
		normalized := d.Format(time.DateOnly)
		if normalized != s {
			e.Changes = append(e.Changes, fmt.Sprintf("date %q → %q", s, normalized))
		}
		return normalized
	}
	return s
}

// dayOf returns the day of month as written in s, so a date that rolled over
// into the next month can be caught.
func dayOf(s, layout string) int {
	d, _ := time.Parse(layout, s)
	return d.Day()
}
