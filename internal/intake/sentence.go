package intake

import (
	"slices"
)

// sentences splits text into sentences, and each sentence into the pieces
// between its commas, merging pieces that only make sense together: "natal,
// rn" and "dec 4, 7".
func sentences(text string) [][][]token {
	var out [][][]token
	for _, sentence := range sentenceBreak.Split(text, -1) {
		var merged [][]token
		for _, piece := range commaPieces(tokenize(sentence)) {
			merged = mergePiece(merged, piece)
		}
		if len(merged) > 0 {
			out = append(out, merged)
		}
	}
	return out
}

func commaPieces(tokens []token) [][]token {
	var out [][]token
	var piece []token
	for _, t := range tokens {
		if t.norm == "," {
			out, piece = appendPiece(out, piece), nil
			continue
		}
		piece = append(piece, t)
	}
	return appendPiece(out, piece)
}

// mergePiece joins a piece to the one before when it's only a state code or
// only dates.
func mergePiece(merged [][]token, piece []token) [][]token {
	if len(merged) == 0 || !continuesPrevious(piece) {
		return append(merged, piece)
	}
	last := len(merged) - 1
	if !isStateCode(piece, 0) {
		piece = append([]token{and}, piece...)
	}
	merged[last] = append(slices.Clip(merged[last]), piece...)
	return merged
}

// and joins pieces that were split at a comma.
var and = token{text: "and", norm: "and"}

func continuesPrevious(piece []token) bool {
	if len(piece) == 1 && isStateCode(piece, 0) {
		return true
	}
	spans, used := dateSpans(piece)
	return len(spans) > 0 && !slices.Contains(used, false)
}

// sentence reads one sentence's pieces. Names with no place yet wait for the
// next piece that has one: "John, Guy and Linda from Natal RN".
func (p *parser) sentence(pieces [][]token) {
	var waiting []token
	for _, piece := range pieces {
		switch {
		case len(placesIn(piece)) > 0:
			p.teamPiece(joinPieces(waiting, piece))
			waiting = nil
		case p.countPiece(piece):
		case isTimeOff(piece):
			p.timeOffPiece(piece)
		case onlyFillers(piece):
		default:
			waiting = joinPieces(waiting, piece)
		}
	}
	if len(waiting) > 0 {
		p.problem(waiting, `not understood; write a place like "from Natal RN" or dates like "15 to 19 feb"`)
	}
}

func onlyFillers(piece []token) bool {
	return !slices.ContainsFunc(piece, func(t token) bool { return !isAny(t, fillers...) })
}

// joinPieces puts back the comma between two pieces as "and".
func joinPieces(first, second []token) []token {
	if len(first) == 0 {
		return second
	}
	return append(append(slices.Clip(first), and), second...)
}
