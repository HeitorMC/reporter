package intake

import (
	"slices"

	"github.com/HeitorMC/reporter/internal/config"
)

// teamPiece reads names and places: "john and guy from natal rn".
func (p *parser) teamPiece(tokens []token) {
	start := 0
	for _, pl := range placesIn(tokens) {
		p.addNamed(nameGroups(tokens[start:pl.keyword]), pl, tokens[start:pl.state+1])
		start = pl.state + 1
	}
	if rest := tokens[start:]; !onlyFillers(rest) {
		p.problem(rest, `has no place; write it like "from Natal RN"`)
	}
}

func (p *parser) addNamed(groups [][]token, pl place, part []token) {
	if len(groups) == 0 {
		p.problem(part, "names no one before the place")
		return
	}
	for _, g := range groups {
		if n, ok := countIn(g); ok {
			p.problem(part, "%d workers from %s, %s have no names; write them like \"Ana and Bia from %s %s\"", n, pl.city, pl.code, pl.city, pl.code)
			continue
		}
		p.result.Workers = append(p.result.Workers, config.Worker{Name: properName(g), State: pl.code, City: pl.city})
	}
}

// countPiece reads "3 workers", which the names that follow are checked
// against.
func (p *parser) countPiece(tokens []token) bool {
	n, ok := countIn(tokens)
	if ok {
		p.count, p.countTxt = p.count+n, joinText(tokens)
	}
	return ok
}

// timeOffWords mark a piece as time off even before its dates are read.
var timeOffWords = []string{"off", "pto", "folga", "vacation", "vacations", "holiday", "holidays", "ferias", "sick", "atestado", "doente", "leave", "licenca", "ausente", "away"}

func isTimeOff(tokens []token) bool {
	spans, _ := dateSpans(tokens)
	return len(spans) > 0 || slices.ContainsFunc(tokens, func(t token) bool { return isAny(t, timeOffWords...) })
}

// labelFor names the kind of time off; PTO unless the piece says otherwise.
func labelFor(tokens []token) string {
	switch {
	case slices.ContainsFunc(tokens, func(t token) bool { return isAny(t, "vacation", "vacations", "ferias") }):
		return "Vacation"
	case slices.ContainsFunc(tokens, func(t token) bool { return isAny(t, "sick", "atestado", "doente") }):
		return "Sick leave"
	}
	return config.DefaultTimeOffLabel
}
