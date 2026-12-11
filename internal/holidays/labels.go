package holidays

import (
	"fmt"
	"slices"
	"strings"

	"github.com/HeitorMC/reporter/internal/calendar"
)

// label normalizes scope or kind: from the field itself when the model sent a
// value map understands, otherwise from the model's "type", which mixes both
// (like "municipal_holiday" or "state_point_facultativo").
func (e *Entry) label(field, value, typeHint string, mapping func(string) string) string {
	if mapped := mapping(value); mapped != "" {
		if mapped != value {
			e.Changes = append(e.Changes, fmt.Sprintf("%s %q → %q", field, value, mapped))
		}
		return mapped
	}
	if mapped := mapping(typeHint); mapped != "" {
		e.Changes = append(e.Changes, fmt.Sprintf("%s %q from type %q", field, mapped, typeHint))
		return mapped
	}
	return value
}

// scopeOf maps the words models use for the law's level, in English or
// Portuguese, to state or city. It returns "" when it can't tell.
func scopeOf(s string) string {
	s = strings.ToLower(s)
	switch {
	case containsAny(s, "city", "munic"):
		return string(ScopeCity)
	case containsAny(s, "state", "estad", "estado"):
		return string(ScopeState)
	}
	return ""
}

// kindOf maps holiday words to holiday, and decree words to ponto_facultativo.
// Decree words win: "state_point_facultativo" is a ponto facultativo.
func kindOf(s string) string {
	s = strings.ToLower(s)
	switch {
	case containsAny(s, "ponto", "point", "facultativ", "optional"):
		return string(calendar.PontoFacultativo)
	case containsAny(s, "holiday", "feriado"):
		return string(calendar.Holiday)
	}
	return ""
}

func containsAny(s string, words ...string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(s, w) })
}
