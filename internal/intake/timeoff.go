package intake

import (
	"slices"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
)

// timeOffPiece reads who is off and when: "alex off dec 4 and 7",
// "todos de férias de 23/12 a 03/01".
func (p *parser) timeOffPiece(tokens []token) {
	spans, used := dateSpans(tokens)
	if len(spans) == 0 {
		p.problem(tokens, `has no date; write it like "15 to 19 feb" or "2027-02-15"`)
		return
	}
	who, err := findPeople(tokens, used, p.knownTeam())
	if err != nil {
		p.problem(tokens, "%v", err)
		return
	}
	if len(who.workers) == 0 && !who.everyone {
		p.problem(tokens, "names no one on the team; the team is %s", names(p.knownTeam()))
		return
	}
	fillMonths(spans)
	p.addTimeOff(tokens, spans, who, labelFor(tokens))
}

func (p *parser) addTimeOff(tokens []token, spans []span, who people, label string) {
	for _, s := range spans {
		from, to, err := resolve(s, p.today)
		if err != nil {
			p.problem(tokens, "%v", err)
			continue
		}
		for _, w := range p.whoFor(who, from, to) {
			p.result.TimeOff = append(p.result.TimeOff, config.TimeOffEntry{Worker: w.Name, From: from, To: to, Label: label})
		}
	}
}

func (p *parser) whoFor(who people, from, to time.Time) []config.Worker {
	if who.everyone {
		return onTeam(p.knownTeam(), from, to)
	}
	return who.workers
}

// knownTeam is the team plus the workers added earlier in the same text.
func (p *parser) knownTeam() []config.Worker {
	return append(slices.Clone(p.team), p.result.Workers...)
}
