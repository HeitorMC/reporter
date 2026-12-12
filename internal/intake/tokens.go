package intake

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// token is one word, number, date or separator of a sentence. norm is the
// text in lower case without accents, for matching.
type token struct {
	text string
	norm string
}

var tokenPattern = regexp.MustCompile(`\d{4}-\d{2}-\d{2}|\d{1,2}/\d{1,2}(?:/\d{2,4})?|\d+(?:st|nd|rd|th|º|ª)?|[\p{L}'’]+|[,&/-]`)

func tokenize(text string) []token {
	words := tokenPattern.FindAllString(text, -1)
	tokens := make([]token, 0, len(words))
	for _, w := range words {
		tokens = append(tokens, token{text: w, norm: fold(w)})
	}
	return tokens
}

var stripMarks = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// fold lower-cases text and drops accents, so "João" matches "joao".
func fold(text string) string {
	plain, _, err := transform.String(stripMarks, strings.ToLower(text))
	if err != nil {
		return strings.ToLower(text)
	}
	return plain
}

var sentenceBreak = regexp.MustCompile(`[.;:!?\n]+`)

func appendPiece(out [][]token, piece []token) [][]token {
	if len(piece) == 0 {
		return out
	}
	return append(out, piece)
}

func joinText(tokens []token) string {
	words := make([]string, len(tokens))
	for i, t := range tokens {
		words[i] = t.text
	}
	return strings.Join(words, " ")
}

func isAny(t token, words ...string) bool {
	return slices.Contains(words, t.norm)
}

// connectors stay lower case inside names and cities: "Rio de Janeiro".
var connectors = []string{"de", "da", "do", "das", "dos", "e", "di", "van", "von"}

// properName capitalizes words typed in lower case and leaves the rest as
// typed: "rio de janeiro" becomes "Rio de Janeiro", "McDonald" stays.
func properName(tokens []token) string {
	words := make([]string, len(tokens))
	for i, t := range tokens {
		words[i] = t.text
		if t.text != strings.ToLower(t.text) || (i > 0 && isAny(t, connectors...)) {
			continue
		}
		r := []rune(t.text)
		words[i] = string(unicode.ToUpper(r[0])) + string(r[1:])
	}
	return strings.Join(words, " ")
}
