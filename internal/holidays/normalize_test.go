package holidays

import (
	"reflect"
	"strings"
	"testing"
)

const curitibaLaw = "https://legisladocexterno.curitiba.pr.gov.br/VisualizarHTML.aspx?id=20655"

func TestNormalizeKeepsACanonicalAnswerAsIs(t *testing.T) {
	answer, err := Normalize(`{"holidays":[{"date":"2026-09-08","name":"Nossa Senhora da Luz","scope":"city","kind":"holiday","source_url":"`+curitibaLaw+`"}]}`, 2026)
	if err != nil {
		t.Fatal(err)
	}
	want := Candidate{Date: "2026-09-08", Name: "Nossa Senhora da Luz", Scope: "city", Kind: "holiday", SourceURL: curitibaLaw}
	if len(answer.Entries) != 1 || answer.Entries[0].Normalized != want || len(answer.Entries[0].Changes) != 0 {
		t.Errorf("entries = %+v, want %+v with no changes", answer.Entries, want)
	}
}

// The shapes below are what live runs returned in December 2026.

func TestNormalizeGptOssShape(t *testing.T) {
	content := `{"holidays":[
		{"date":"04/06/2026","description":"Corpus Christi – feriado religioso municipal","source_url":"` + curitibaLaw + `","type":"municipal_holiday"},
		{"date":"16/02/2026","description":"Ponto facultativo – Carnaval (estado)","source_url":"https://www.fazenda.pr.gov.br/decreto.pdf","type":"state_point_facultativo"}]}`
	answer, err := Normalize(content, 2026)
	if err != nil {
		t.Fatal(err)
	}
	corpus := answer.Entries[0]
	want := Candidate{Date: "2026-06-04", Name: "Corpus Christi – feriado religioso municipal", Scope: "city", Kind: "holiday", SourceURL: curitibaLaw}
	if corpus.Normalized != want {
		t.Errorf("normalized = %+v, want %+v", corpus.Normalized, want)
	}
	wantChanges := []string{`date "04/06/2026" → "2026-06-04"`, `name from "description"`, `scope "city" from type "municipal_holiday"`, `kind "holiday" from type "municipal_holiday"`}
	if !sameItems(corpus.Changes, wantChanges) {
		t.Errorf("changes = %q, want %q", corpus.Changes, wantChanges)
	}
	if carnaval := answer.Entries[1].Normalized; carnaval.Scope != "state" || carnaval.Kind != "ponto_facultativo" {
		t.Errorf("state_point_facultativo → scope %q, kind %q; want state, ponto_facultativo", carnaval.Scope, carnaval.Kind)
	}
}

func TestNormalizeGlmShape(t *testing.T) {
	content := "```json\n[\n  {\n    \"date\": \"2026-09-08\",\n    \"scope\": \"city\",\n    \"kind\": \"holiday\",\n    \"source_url\": \"" + curitibaLaw + "\"\n  }\n]\n```\n\nNotes on what I found: ..."
	answer, err := Normalize(content, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if got := answer.Entries[0].Normalized; got.Date != "2026-09-08" || got.Name != "" || got.Scope != "city" {
		t.Errorf("normalized = %+v, want the date and scope kept and no name", got)
	}
	if answer.Content != content {
		t.Error("Content must keep the answer exactly as sent")
	}
}

func TestNormalizePortugueseShape(t *testing.T) {
	content := `{"feriados":[{"Data":"08/09","Nome":"Nossa Senhora da Luz","Esfera":"municipal","Tipo":"feriado","Fonte":"` + curitibaLaw + `"}]}`
	answer, err := Normalize(content, 2026)
	if err != nil {
		t.Fatal(err)
	}
	want := Candidate{Date: "2026-09-08", Name: "Nossa Senhora da Luz", Scope: "city", Kind: "holiday", SourceURL: curitibaLaw}
	if got := answer.Entries[0].Normalized; got != want {
		t.Errorf("normalized = %+v, want %+v", got, want)
	}
}

func TestNormalizeDates(t *testing.T) {
	tests := map[string]string{
		"2026-09-08":    "2026-09-08",
		"08/09/2026":    "2026-09-08",
		"8/9/2026":      "2026-09-08",
		"08/09":         "2026-09-08",
		"29/02":         "29/02", // 2026 has no 29/02: left as sent, for Accept to reject
		"8 de setembro": "8 de setembro",
	}
	for in, want := range tests {
		var e Entry
		if got := e.date(in, 2026); got != want {
			t.Errorf("date(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeLabels(t *testing.T) {
	scopes := map[string]string{"city": "city", "municipal": "city", "Município": "city", "state": "state", "estadual": "state", "national": ""}
	for in, want := range scopes {
		if got := scopeOf(in); got != want {
			t.Errorf("scopeOf(%q) = %q, want %q", in, got, want)
		}
	}
	kinds := map[string]string{"holiday": "holiday", "Feriado": "holiday", "municipal_holiday": "holiday",
		"ponto facultativo": "ponto_facultativo", "state_point_facultativo": "ponto_facultativo", "optional": "ponto_facultativo", "x": "",
		// Both kinds of word: decree words win.
		"optional_holiday": "ponto_facultativo", "feriado (ponto facultativo)": "ponto_facultativo"}
	for in, want := range kinds {
		if got := kindOf(in); got != want {
			t.Errorf("kindOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeStripsControlCharactersFromNames(t *testing.T) {
	answer, _ := Normalize(`[{"name":"Nossa Senhora \u001b[31mda Luz\u001b[0m\n"}]`, 2026)
	if got := answer.Entries[0].Normalized.Name; got != "Nossa Senhora da Luz" {
		t.Errorf("name = %q", got)
	}
}

func TestNormalizeKeepsTheRawEntry(t *testing.T) {
	raw := `{"Data":"08/09","Nome":"X"}`
	answer, _ := Normalize("["+raw+"]", 2026)
	if string(answer.Entries[0].Raw) != raw {
		t.Errorf("raw = %s, want %s", answer.Entries[0].Raw, raw)
	}
}

func TestNormalizeErrors(t *testing.T) {
	tests := map[string]string{
		"I found no holidays.": "no JSON object or array",
		`{"result":"none"}`:    `no "holidays" list in the answer`,
		`{"holidays":"none"}`:  `no "holidays" list in the answer`,
	}
	for content, want := range tests {
		if _, err := Normalize(content, 2026); err == nil || err.Error() != want {
			t.Errorf("Normalize(%q) error = %v, want %q", content, err, want)
		}
	}
}

func TestNormalizeMarksEntriesThatAreNotObjects(t *testing.T) {
	answer, err := Normalize(`["08/09 Nossa Senhora da Luz"]`, 2026)
	if err != nil || len(answer.Entries) != 1 || !strings.HasPrefix(answer.Entries[0].Changes[0], "not a JSON object") {
		t.Errorf("entries = %+v, %v", answer.Entries, err)
	}
}

func sameItems(a, b []string) bool {
	return len(a) == len(b) && reflect.DeepEqual(toSet(a), toSet(b))
}

func toSet(items []string) map[string]bool {
	set := map[string]bool{}
	for _, i := range items {
		set[i] = true
	}
	return set
}
