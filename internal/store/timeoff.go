package store

import (
	"fmt"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// AddTimeOff proposes adding days, or ranges of days, off, in one change.
func (f Files) AddTimeOff(entries ...config.TimeOffEntry) (Change, error) {
	summary := make([]string, 0, len(entries))
	for _, e := range entries {
		summary = append(summary, fmt.Sprintf("add %s for %q: %s", e.Label, e.Worker, rangeText(e.From, e.To)))
	}
	return f.proposeTimeOff(summary, func(doc yamlfile.Document) error {
		seq := yamlfile.Child(doc.Top(), "time_off", yaml.SequenceNode)
		for _, e := range entries {
			seq.Content = append(seq.Content, timeOffNode(e))
		}
		return nil
	})
}

func timeOffNode(e config.TimeOffEntry) *yaml.Node {
	pairs := []yamlfile.Pair{{Key: "worker", Value: yamlfile.Text(e.Worker)}}
	if e.From.Equal(e.To) {
		pairs = append(pairs, yamlfile.Pair{Key: "date", Value: dateNode(e.From)})
	} else {
		pairs = append(pairs, yamlfile.Pair{Key: "from", Value: dateNode(e.From)}, yamlfile.Pair{Key: "to", Value: dateNode(e.To)})
	}
	pairs = append(pairs, yamlfile.Pair{Key: "label", Value: yamlfile.Text(e.Label)})
	return yamlfile.Mapping(pairs...)
}

// RemoveTimeOff proposes deleting entry n (counting from 1, in file order, the
// numbering error messages use) from time_off.yml.
func (f Files) RemoveTimeOff(n int) (Change, error) {
	summary := []string{fmt.Sprintf("remove time off entry %d", n)}
	return f.proposeTimeOff(summary, func(doc yamlfile.Document) error {
		seq := yamlfile.Child(doc.Top(), "time_off", yaml.SequenceNode)
		if n < 1 || n > len(seq.Content) {
			return fmt.Errorf("time off entry %d doesn't exist; want 1 to %d", n, len(seq.Content))
		}
		seq.Content = slices.Delete(seq.Content, n-1, n)
		return nil
	})
}

// AnswerPonto proposes recording whether the team took the ponto facultativo
// on day off (202612011501-ask-about-each-ponto-facultativo).
func (f Files) AnswerPonto(day time.Time, answer config.PontoAnswer) (Change, error) {
	summary := []string{fmt.Sprintf("answer ponto facultativo %s: %s", dayMonth(day), answer)}
	return f.proposeTimeOff(summary, func(doc yamlfile.Document) error {
		pontos := yamlfile.Child(doc.Top(), "pontos_facultativos", yaml.MappingNode)
		yamlfile.Set(pontos, day.Format(time.DateOnly), yamlfile.Plain(string(answer)))
		return nil
	})
}

// proposeTimeOff checks time_off.yml against the workers config.yml has now.
func (f Files) proposeTimeOff(summary []string, e edit) (Change, error) {
	cfg, err := config.LoadConfig(f.Config)
	if err != nil {
		return Change{}, err
	}
	return propose(f.TimeOff, summary, e, func(name string, data []byte) error {
		_, err := config.ParseTimeOff(name, data, cfg.Workers)
		return err
	})
}

func rangeText(from, to time.Time) string {
	if from.Equal(to) {
		return dayMonth(from)
	}
	return dayMonth(from) + " to " + dayMonth(to)
}
