package cli

import (
	"cmp"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/HeitorMC/reporter/internal/envfile"
	"github.com/HeitorMC/reporter/internal/holidays"
	"github.com/HeitorMC/reporter/internal/intake"
	"github.com/HeitorMC/reporter/internal/ollama"
)

var errNoAPIKey = errors.New("OLLAMA_API_KEY is not set; export it, or put OLLAMA_API_KEY=... in a .env file in this folder (never commit it)")

// NewOllamaFetcher returns App.NewFetcher for Ollama Cloud. It reads the key
// and the optional REPORT_OLLAMA_URL from the environment first, then from
// dotenvPath, and only when a fetch actually starts.
func NewOllamaFetcher(getenv func(string) string, dotenvPath string) func(model string, progress io.Writer) (holidays.Fetcher, error) {
	return func(model string, progress io.Writer) (holidays.Fetcher, error) {
		client, err := newOllamaClient(getenv, dotenvPath)
		if err != nil {
			return nil, err
		}
		return holidays.NewOllamaAgent(client, model, progress), nil
	}
}

// NewOllamaReader returns App.NewReader, which reads typed text the grammar
// couldn't, with the same key lookup as NewOllamaFetcher.
func NewOllamaReader(getenv func(string) string, dotenvPath string) func(model string) (intake.Reader, error) {
	return func(model string) (intake.Reader, error) {
		client, err := newOllamaClient(getenv, dotenvPath)
		if err != nil {
			return nil, err
		}
		return intake.NewModelReader(client, model), nil
	}
}

func newOllamaClient(getenv func(string) string, dotenvPath string) (ollama.Client, error) {
	dotenv, err := envfile.Read(dotenvPath)
	if err != nil {
		return ollama.Client{}, err
	}
	key := envfile.Lookup("OLLAMA_API_KEY", getenv, dotenv)
	if key == "" {
		return ollama.Client{}, errNoAPIKey
	}
	baseURL := cmp.Or(envfile.Lookup("REPORT_OLLAMA_URL", getenv, dotenv), ollama.DefaultBaseURL)
	return ollama.NewClient(baseURL, key, &http.Client{Timeout: 2 * time.Minute}), nil
}
