package store

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/HeitorMC/reporter/internal/config"
	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// Header is what config.yml says about the client, before any worker.
type Header struct {
	Title    string
	FileName string
	// HoursPerDay and Timezone fall back to the config defaults when zero.
	HoursPerDay int
	Timezone    string
}

const configComment = `Workers and settings for one client. Change it with report worker add,
report worker leave, or by hand.`

// Init proposes config.yml for a new client. It refuses when the file exists.
func (f Files) Init(h Header) (Change, error) {
	summary := []string{fmt.Sprintf("create %s for %q", f.Config, h.Title)}
	return propose(f.Config, summary, func(doc yamlfile.Document) error {
		if len(doc.Top().Content) > 0 {
			return errors.New(f.Config + " already exists; this folder already has a client")
		}
		fillHeader(doc.Top(), h)
		return nil
	}, checkConfig)
}

func fillHeader(top *yaml.Node, h Header) {
	hours := cmp.Or(h.HoursPerDay, config.DefaultHoursPerDay)
	top.HeadComment = configComment
	for _, p := range []yamlfile.Pair{
		{Key: "title", Value: yamlfile.Text(h.Title)},
		{Key: "file_name", Value: yamlfile.Text(h.FileName)},
		{Key: "hours_per_day", Value: yamlfile.Plain(strconv.Itoa(hours))},
		{Key: "timezone", Value: yamlfile.Plain(cmp.Or(h.Timezone, config.DefaultTimezone))},
		{Key: "workers", Value: &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}},
	} {
		yamlfile.Set(top, p.Key, p.Value)
	}
}
