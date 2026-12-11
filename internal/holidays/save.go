package holidays

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/HeitorMC/reporter/internal/yamlfile"
)

const fileHeader = `Written by report holidays fetch. Check every entry against its source
before building a report: the dates come from an AI model reading web pages.
This file stays out of git (202612011500-keep-worker-data-out-of-git).`

// WithLocation returns f with loc added, or replacing the entry for the same
// state and city.
func (f File) WithLocation(loc Location) File {
	locations := slices.DeleteFunc(slices.Clone(f.Locations), func(o Location) bool {
		return o.State == loc.State && o.City == loc.City
	})
	locations = append(locations, loc)
	slices.SortFunc(locations, func(a, b Location) int {
		return cmp.Or(cmp.Compare(a.State, b.State), cmp.Compare(a.City, b.City))
	})
	return File{Year: f.Year, Locations: locations}
}

// Has reports whether f already lists the holidays of state and city.
func (f File) Has(state, city string) bool {
	return slices.ContainsFunc(f.Locations, func(o Location) bool { return o.State == state && o.City == city })
}

// Save writes f to its year's file inside dir, creating dir if needed.
func Save(dir string, f File) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("holidays folder: %w", err)
	}
	return yamlfile.Write(Path(dir, f.Year), fileHeader, f.raw())
}

func (f File) raw() rawFile {
	raw := rawFile{Year: f.Year}
	for _, loc := range f.Locations {
		rawLoc := rawLocation{State: loc.State, City: loc.City, Holidays: []rawHoliday{}}
		for _, h := range loc.Holidays {
			rawLoc.Holidays = append(rawLoc.Holidays, rawHoliday{
				Date: h.Date.Format(time.DateOnly), Name: h.Name, Scope: string(h.Scope), Kind: string(h.Kind), Source: h.Source,
			})
		}
		raw.Locations = append(raw.Locations, rawLoc)
	}
	return raw
}
