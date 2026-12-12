package tui

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/store"
)

// sentenceDialog reads what the person types about the team or time off
// with the intake grammar, and asks the model when the grammar gets stuck
// and there's a key (202612111709-read-typed-text-with-a-grammar-first-a-model-only-as-fallback).
type sentenceDialog struct {
	input    textinput.Model
	deps     Deps
	team     []config.Worker
	problems []intake.Problem
	note     string
}

// modelReadMsg is the model's reading of the text.
type modelReadMsg struct {
	result intake.Result
	err    error
}

func newSentenceDialog(deps Deps, team []config.Worker, placeholder string) sentenceDialog {
	input := textinput.New()
	input.Placeholder = placeholder
	input.Focus()
	return sentenceDialog{input: input, deps: deps, team: team}
}

func (d sentenceDialog) update(msg tea.Msg) (dialog, tea.Cmd) {
	switch msg := msg.(type) {
	case modelReadMsg:
		return d.modelRead(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return nil, nil
		case "enter":
			return d.read()
		}
	}
	var cmd tea.Cmd
	d.input, cmd = d.input.Update(msg)
	return d, cmd
}

func (d sentenceDialog) read() (dialog, tea.Cmd) {
	text := strings.TrimSpace(d.input.Value())
	if text == "" {
		return d, nil
	}
	r := intake.Parse(text, d.team, d.deps.Today)
	if r.Understood() {
		return nil, proposeResult(d.deps.Files, r)
	}
	d.problems = r.Problems
	reader, err := d.deps.NewReader(d.deps.Model)
	if err != nil {
		d.note = "Rewrite those parts. With OLLAMA_API_KEY set, " + d.deps.Model + " would read it."
		return d, nil
	}
	d.note = "Asking " + d.deps.Model + " to read it."
	return d, askModel(d.deps.Context, reader, text, d.team, d.deps.Today)
}

func askModel(ctx context.Context, reader intake.Reader, text string, team []config.Worker, today time.Time) tea.Cmd {
	return func() tea.Msg {
		r, err := reader.Read(ctx, text, team, today)
		return modelReadMsg{result: r, err: err}
	}
}

func (d sentenceDialog) modelRead(msg modelReadMsg) (dialog, tea.Cmd) {
	switch {
	case msg.err != nil:
		d.note = msg.err.Error()
	case !msg.result.Understood():
		d.problems, d.note = msg.result.Problems, d.deps.Model+" couldn't read those parts either."
	default:
		return nil, proposeResult(d.deps.Files, msg.result)
	}
	return d, nil
}

// proposeResult proposes the new workers, then the time off.
func proposeResult(files store.Files, r intake.Result) tea.Cmd {
	var proposals []proposal
	if len(r.Workers) > 0 {
		proposals = append(proposals, func() (store.Change, error) { return files.AddWorkers(r.Workers...) })
	}
	if len(r.TimeOff) > 0 {
		proposals = append(proposals, func() (store.Change, error) { return files.AddTimeOff(r.TimeOff...) })
	}
	if len(proposals) == 0 {
		return status("Found no workers and no time off in that text.", true)
	}
	return propose(r.ReadBy, proposals...)
}

func (d sentenceDialog) view() string {
	var b strings.Builder
	b.WriteString("Type it the way you'd say it\n" + d.input.View() + "\n")
	for _, p := range d.problems {
		b.WriteString(errorStyle.Render(p.String()) + "\n")
	}
	if d.note != "" {
		b.WriteString(d.note + "\n")
	}
	b.WriteString(dimStyle.Render("enter reads it · esc cancels"))
	return b.String()
}
