package config

import (
	"time"

	"reporter/internal/yamlfile"
)

// SavePontoAnswer records the team's answer for the ponto facultativo on day in
// time_off.yml, creating the file if needed and keeping its comments.
func SavePontoAnswer(path string, day time.Time, answer PontoAnswer) error {
	return yamlfile.SetEntry(path, "pontos_facultativos", day.Format(time.DateOnly), string(answer))
}
