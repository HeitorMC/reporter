// Package envfile reads KEY=VALUE lines from a .env file, where the author
// keeps secrets like OLLAMA_API_KEY. The file is gitignored and never
// committed. Errors name the line number but never its content, which may be
// a secret.
package envfile

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// Read parses the file at path. A missing file means no values.
func Read(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	values := map[string]string{}
	scanner := bufio.NewScanner(f)
	for n := 1; scanner.Scan(); n++ {
		if err := parseLine(scanner.Text(), values); err != nil {
			return nil, fmt.Errorf("%s: line %d: %w", path, n, err)
		}
	}
	return values, scanner.Err()
}

func parseLine(line string, values map[string]string) error {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return nil
	}
	line, _ = strings.CutPrefix(line, "export ")
	key, value, ok := strings.Cut(line, "=")
	key = strings.TrimSpace(key)
	if !ok || key == "" {
		return errors.New("want KEY=VALUE")
	}
	values[key] = unquote(strings.TrimSpace(value))
	return nil
}

func unquote(value string) string {
	for _, quote := range []string{`"`, `'`} {
		if len(value) >= 2 && strings.HasPrefix(value, quote) && strings.HasSuffix(value, quote) {
			return value[1 : len(value)-1]
		}
	}
	return value
}

// Lookup returns key from the environment, or from the file when the
// environment doesn't set it.
func Lookup(key string, getenv func(string) string, file map[string]string) string {
	return cmp.Or(getenv(key), file[key])
}
