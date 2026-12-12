package store

import (
	"fmt"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/yamlfile"
)

// RemoveHoliday proposes deleting one fetched state or city holiday, like a
// city holiday a worker traded for another day.
func (f Files) RemoveHoliday(state, city string, day time.Time) (Change, error) {
	path := holidays.Path(f.HolidaysDir, day.Year())
	summary := []string{fmt.Sprintf("remove the %s holiday of %s, %s", dayMonth(day), city, state)}
	return propose(path, summary, func(doc yamlfile.Document) error {
		list, err := locationHolidays(doc, path, state, city)
		if err != nil {
			return err
		}
		i := itemIndex(list, "date", day.Format(time.DateOnly))
		if i < 0 {
			return fmt.Errorf("%s, %s has no holiday on %s in %s", city, state, dayMonth(day), path)
		}
		list.Content = slices.Delete(list.Content, i, i+1)
		return nil
	}, func(name string, data []byte) error {
		_, err := holidays.Parse(name, data, day.Year())
		return err
	})
}

func locationHolidays(doc yamlfile.Document, path, state, city string) (*yaml.Node, error) {
	locations := yamlfile.Child(doc.Top(), "locations", yaml.SequenceNode)
	i := slices.IndexFunc(locations.Content, func(loc *yaml.Node) bool {
		s, c := yamlfile.Lookup(loc, "state"), yamlfile.Lookup(loc, "city")
		return s != nil && c != nil && s.Value == state && c.Value == city
	})
	if i < 0 {
		return nil, fmt.Errorf("%s, %s is not in %s", city, state, path)
	}
	return yamlfile.Child(locations.Content[i], "holidays", yaml.SequenceNode), nil
}
