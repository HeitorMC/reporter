// Package intake reads what a person types about the team and its time off,
// like "3 workers. João and Lucas from Natal RN, Marina from Salvador BA" or
// "Marina off 15 to 19 feb", into workers and time off entries for the store
// to propose. A small grammar reads it first; a language model reads what the
// grammar can't, when there's a key for one
// (202612111709-read-typed-text-with-a-grammar-first-a-model-only-as-fallback).
package intake

import (
	"fmt"
	"time"

	"github.com/HeitorMC/reporter/internal/config"
)

// Result is what a text said. Nothing in it is written yet: the store
// proposes it and the person confirms.
type Result struct {
	Workers  []config.Worker
	TimeOff  []config.TimeOffEntry
	Problems []Problem
	// ReadBy is "grammar", or the model that read the text.
	ReadBy string
}

// Problem is a part of the text that couldn't be read, as typed, and why.
type Problem struct {
	Part   string
	Reason string
}

func (p Problem) String() string {
	return fmt.Sprintf("%q: %s", p.Part, p.Reason)
}

// Understood reports whether every part of the text was read.
func (r Result) Understood() bool {
	return len(r.Problems) == 0
}

// Parse reads text with the grammar. team is who time off can name; today
// fills in missing months and years.
func Parse(text string, team []config.Worker, today time.Time) Result {
	p := parser{team: team, today: today, result: Result{ReadBy: "grammar"}}
	for _, sentence := range sentences(text) {
		p.sentence(sentence)
	}
	p.checkCount()
	return p.result
}

type parser struct {
	team     []config.Worker
	today    time.Time
	result   Result
	count    int
	countTxt string
}

func (p *parser) problem(tokens []token, format string, args ...any) {
	p.result.Problems = append(p.result.Problems, Problem{Part: joinText(tokens), Reason: fmt.Sprintf(format, args...)})
}

func (p *parser) checkCount() {
	if p.count > 0 && p.count != len(p.result.Workers) {
		p.problem(tokenize(p.countTxt), "says %d workers but names %d", p.count, len(p.result.Workers))
	}
}
