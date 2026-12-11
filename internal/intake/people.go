package intake

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
)

// everyoneWords mean the whole team.
var everyoneWords = []string{"everyone", "everybody", "all", "todos", "todas", "team", "equipe", "we", "us", "nos", "galera", "pessoal"}

// notNames are short words that must never match a name by prefix.
var notNames = []string{"off", "the", "and", "for", "from", "will", "have", "has", "are", "was", "out", "pto", "day", "days", "dia", "dias", "esta", "vai", "vao", "com", "sem", "por", "para"}

// people finds who a time off piece is about: workers named by full name,
// first name or the start of a first name ("alex"), or everyone.
type people struct {
	workers  []config.Worker
	everyone bool
}

func findPeople(tokens []token, used []bool, team []config.Worker) (people, error) {
	var found people
	for i := 0; i < len(tokens); i++ {
		if used[i] {
			continue
		}
		if isAny(tokens[i], everyoneWords...) {
			found.everyone = true
			continue
		}
		w, width, err := matchWorker(tokens[i:], team)
		if err != nil {
			return people{}, err
		}
		if width > 0 && !slices.ContainsFunc(found.workers, sameName(w)) {
			found.workers = append(found.workers, w)
		}
		i += max(width, 1) - 1
	}
	return found, nil
}

// matchWorker matches the tokens at the start of rest to one worker and says
// how many tokens the name took; 0 means no match.
func matchWorker(rest []token, team []config.Worker) (config.Worker, int, error) {
	for _, w := range team {
		if words := strings.Fields(fold(w.Name)); startsWith(rest, words) {
			return w, len(words), nil
		}
	}
	return matchFirstName(rest[0], team)
}

func matchFirstName(t token, team []config.Worker) (config.Worker, int, error) {
	if len([]rune(t.norm)) < 3 || isAny(t, notNames...) {
		return config.Worker{}, 0, nil
	}
	var matches []config.Worker
	for _, w := range team {
		if first := strings.Fields(fold(w.Name))[0]; first == t.norm || strings.HasPrefix(first, t.norm) {
			matches = append(matches, w)
		}
	}
	if len(matches) > 1 {
		return config.Worker{}, 0, fmt.Errorf("%q could be %s; use the full name", t.text, names(matches))
	}
	if len(matches) == 0 {
		return config.Worker{}, 0, nil
	}
	return matches[0], 1, nil
}

func startsWith(rest []token, words []string) bool {
	if len(rest) < len(words) {
		return false
	}
	for i, w := range words {
		if rest[i].norm != w {
			return false
		}
	}
	return true
}

func sameName(w config.Worker) func(config.Worker) bool {
	return func(o config.Worker) bool { return o.Name == w.Name }
}

func names(workers []config.Worker) string {
	list := make([]string, len(workers))
	for i, w := range workers {
		list[i] = w.Name
	}
	return strings.Join(list, " or ")
}

// onTeam returns the workers on the team for at least one day of from to to.
func onTeam(team []config.Worker, from, to time.Time) []config.Worker {
	var active []config.Worker
	for _, w := range team {
		if (w.Start.IsZero() || !w.Start.After(to)) && (w.End.IsZero() || !w.End.Before(from)) {
			active = append(active, w)
		}
	}
	return active
}
