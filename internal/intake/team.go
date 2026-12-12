package intake

import (
	"strconv"
	"strings"

	"github.com/HeitorMC/reporter/internal/config"
)

// place is "from Natal RN" inside a team piece: the keyword, the city words
// and the state code, by token index.
type place struct {
	keyword, state int
	city           string
	code           string
}

// strongPlaceWords win over "de" when both appear, so "Pedro do Rio de
// Janeiro RJ" reads the city as "Rio de Janeiro".
var (
	strongPlaceWords = []string{"from", "do", "da"}
	weakPlaceWords   = []string{"de", "em", "in"}
	nameSeparators   = []string{"and", "e", "&"}
)

// placesIn finds each "from <city> <UF>" in a piece, left to right.
func placesIn(tokens []token) []place {
	var found []place
	start := 0
	for u := range tokens {
		if !isStateCode(tokens, u) {
			continue
		}
		if k := placeKeyword(tokens, start, u); k >= 0 {
			city := strings.Trim(properName(trimSlashes(tokens[k+1:u])), " ")
			found = append(found, place{keyword: k, state: u, city: city, code: strings.ToUpper(tokens[u].norm)})
			start = u + 1
		}
	}
	return found
}

// isStateCode is a state code at the end of a piece or before "and".
func isStateCode(tokens []token, u int) bool {
	if len(tokens[u].norm) != 2 || !config.IsBrazilianState(strings.ToUpper(tokens[u].norm)) {
		return false
	}
	return u == len(tokens)-1 || isAny(tokens[u+1], nameSeparators...)
}

// placeKeyword returns the index of the word that starts the city before the
// state code at u, or -1.
func placeKeyword(tokens []token, start, u int) int {
	for _, words := range [][]string{strongPlaceWords, weakPlaceWords} {
		for k := u - 2; k >= start; k-- {
			if isAny(tokens[k], words...) {
				return k
			}
		}
	}
	return -1
}

func trimSlashes(tokens []token) []token {
	for len(tokens) > 0 && isAny(tokens[len(tokens)-1], "/", "-") {
		tokens = tokens[:len(tokens)-1]
	}
	return tokens
}

// fillers are words around names that aren't names, including the clause
// in "Bia, que mora em Recife PE" and "Bia, who lives in Recife PE".
var fillers = []string{"hey", "hi", "hello", "oi", "ola", "add", "adicione", "adiciona", "also", "tambem", "plus", "mais", "new", "novo", "nova", "novos", "novas", "the", "o", "a", "os", "as", "and", "e", "we", "have", "temos", "there", "are", "is", "team", "time", "equipe",
	"que", "mora", "moram", "vive", "vivem", "who", "lives", "live", "dev", "devs", "developer", "developers"}

// nameGroups splits the words before a place into names: "john and guy".
func nameGroups(tokens []token) [][]token {
	var groups [][]token
	var current []token
	for _, t := range tokens {
		if isAny(t, nameSeparators...) || t.norm == "&" {
			groups, current = appendPiece(groups, current), nil
			continue
		}
		if len(current) == 0 && isAny(t, fillers...) {
			continue
		}
		current = append(current, t)
	}
	return appendPiece(groups, current)
}

var countWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"um": 1, "uma": 1, "dois": 2, "duas": 2, "tres": 3, "quatro": 4, "cinco": 5, "seis": 6, "sete": 7, "oito": 8, "nove": 9, "dez": 10,
}

var peopleNouns = []string{"worker", "workers", "people", "person", "persons", "guy", "guys", "girl", "girls", "dev", "devs", "developer", "developers", "folks", "member", "members", "pessoa", "pessoas", "cara", "caras", "colaborador", "colaboradores", "membro", "membros", "gente"}

// countIn reads "3 workers" or "duas pessoas" and returns the number.
func countIn(tokens []token) (int, bool) {
	for i := 0; i+1 < len(tokens); i++ {
		n, ok := countWords[tokens[i].norm]
		if !ok {
			n, ok = digitCount(tokens[i].norm)
		}
		if ok && isAny(tokens[i+1], peopleNouns...) {
			return n, true
		}
	}
	return 0, false
}

func digitCount(text string) (int, bool) {
	n, err := strconv.Atoi(text)
	return n, err == nil && n > 0 && n < 100
}
