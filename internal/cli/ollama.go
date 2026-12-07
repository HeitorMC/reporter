package cli

import (
	"cmp"
	"errors"
	"io"
	"net/http"
	"time"

	"reporter/internal/envfile"
	"reporter/internal/holidays"
	"reporter/internal/ollama"
)

var errNoAPIKey = errors.New("OLLAMA_API_KEY is not set; export it, or put OLLAMA_API_KEY=... in a .env file in this folder (never commit it)")

// NewOllamaFetcher returns App.NewFetcher for Ollama Cloud. It reads the key
// and the optional REPORT_OLLAMA_URL from the environment first, then from
// dotenvPath, and only when a fetch actually starts.
func NewOllamaFetcher(getenv func(string) string, dotenvPath string) func(model string, progress io.Writer) (holidays.Fetcher, error) {
	return func(model string, progress io.Writer) (holidays.Fetcher, error) {
		dotenv, err := envfile.Read(dotenvPath)
		if err != nil {
			return nil, err
		}
		key := envfile.Lookup("OLLAMA_API_KEY", getenv, dotenv)
		if key == "" {
			return nil, errNoAPIKey
		}
		baseURL := cmp.Or(envfile.Lookup("REPORT_OLLAMA_URL", getenv, dotenv), ollama.DefaultBaseURL)
		client := ollama.NewClient(baseURL, key, &http.Client{Timeout: 2 * time.Minute})
		return holidays.NewOllamaAgent(client, model, progress), nil
	}
}
