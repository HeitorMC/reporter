package cli

import (
	"fmt"
	"strings"
	"time"

	"reporter/internal/calendar"
	"reporter/internal/config"
)

// askPontos asks about each ponto facultativo and saves every answer to
// time_off.yml right away (202612011501-ask-about-each-ponto-facultativo).
func (a App) askPontos(timeOffPath string, days []calendar.Day) error {
	for _, d := range days {
		answer, err := a.askPonto(d)
		if err != nil {
			return err
		}
		if err := config.SavePontoAnswer(timeOffPath, d.Date, answer); err != nil {
			return err
		}
		fmt.Fprintf(a.Stdout, "Saved %s: %s to %s.\n", d.Date.Format(time.DateOnly), answer, timeOffPath)
	}
	return nil
}

func (a App) askPonto(d calendar.Day) (config.PontoAnswer, error) {
	question := fmt.Sprintf("%s (%s) is a ponto facultativo. Did the team take it off? [y/n] ", d.Name, d.Date.Format("02/01/2006"))
	for {
		answer, err := a.Prompter.Ask(question)
		if err != nil {
			return "", err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "y", "yes":
			return config.PontoOff, nil
		case "n", "no":
			return config.PontoWorked, nil
		}
		fmt.Fprintln(a.Stdout, "Answer y if the team had the day off, or n if they worked.")
	}
}
