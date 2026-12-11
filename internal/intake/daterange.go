package intake

import (
	"errors"
	"slices"
	"time"
)

// ReadRange reads one day or one range of days typed on its own, like "15 to
// 19 feb", "23/12 a 03/01" or "2027-02-15", the way time off text is read.
func ReadRange(text string, today time.Time) (from, to time.Time, err error) {
	tokens := tokenize(text)
	spans, used := dateSpans(tokens)
	if len(spans) != 1 || slices.Contains(used, false) {
		return from, to, errors.New(`write one day or one range, like "15 to 19 feb" or "2027-02-15"`)
	}
	fillMonths(spans)
	return resolve(spans[0], today)
}
