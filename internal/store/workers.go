package store

import (
	"fmt"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// AddWorkers proposes adding workers to config.yml.
func (f Files) AddWorkers(workers ...config.Worker) (Change, error) {
	summary := make([]string, 0, len(workers))
	for _, w := range workers {
		summary = append(summary, fmt.Sprintf("add worker %q (%s, %s)", w.Name, w.City, w.State))
	}
	return propose(f.Config, summary, func(doc yamlfile.Document) error {
		seq := yamlfile.Child(doc.Top(), "workers", yaml.SequenceNode)
		for _, w := range workers {
			seq.Content = append(seq.Content, workerNode(w))
		}
		return nil
	}, checkConfig)
}

func workerNode(w config.Worker) *yaml.Node {
	return yamlfile.Mapping(
		yamlfile.Pair{Key: "name", Value: yamlfile.Text(w.Name)},
		yamlfile.Pair{Key: "state", Value: yamlfile.Text(w.State)},
		yamlfile.Pair{Key: "city", Value: yamlfile.Text(w.City)},
		yamlfile.Pair{Key: "start", Value: dateNode(w.Start)},
		yamlfile.Pair{Key: "end", Value: dateNode(w.End)},
	)
}

// EndWorker proposes setting the last day a worker was on the team. Their
// time off and past reports stay as they are.
func (f Files) EndWorker(name string, end time.Time) (Change, error) {
	summary := []string{fmt.Sprintf("end worker %q on %s", name, dayMonth(end))}
	return propose(f.Config, summary, func(doc yamlfile.Document) error {
		item, err := f.workerItem(doc, name)
		if err != nil {
			return err
		}
		yamlfile.Set(item, "end", dateNode(end))
		return nil
	}, checkConfig)
}

// RemoveWorker proposes deleting a worker from config.yml. It refuses while
// time_off.yml still has their days off; ending the worker keeps both.
func (f Files) RemoveWorker(name string) (Change, error) {
	summary := []string{fmt.Sprintf("remove worker %q", name)}
	return propose(f.Config, summary, func(doc yamlfile.Document) error {
		seq := yamlfile.Child(doc.Top(), "workers", yaml.SequenceNode)
		i := itemIndex(seq, "name", name)
		if i < 0 {
			return notFound("worker", name, f.Config)
		}
		seq.Content = slices.Delete(seq.Content, i, i+1)
		return nil
	}, f.checkConfigAndTimeOff(name))
}

func (f Files) workerItem(doc yamlfile.Document, name string) (*yaml.Node, error) {
	seq := yamlfile.Child(doc.Top(), "workers", yaml.SequenceNode)
	i := itemIndex(seq, "name", name)
	if i < 0 {
		return nil, notFound("worker", name, f.Config)
	}
	return seq.Content[i], nil
}

func (f Files) checkConfigAndTimeOff(removed string) check {
	return func(name string, data []byte) error {
		cfg, err := config.ParseConfig(name, data)
		if err != nil {
			return err
		}
		if _, err := config.LoadTimeOff(f.TimeOff, cfg.Workers); err != nil {
			return fmt.Errorf("can't remove %q while it has time off (%w); remove that first, or end the worker instead", removed, err)
		}
		return nil
	}
}
