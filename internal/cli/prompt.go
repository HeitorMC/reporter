package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Prompter asks the report author a question and returns the line they typed.
type Prompter interface {
	Ask(question string) (string, error)
}

// LinePrompter writes questions to out and reads one answer per line from in.
type LinePrompter struct {
	in  *bufio.Reader
	out io.Writer
}

// NewLinePrompter makes a prompter for a terminal, usually stdin and stdout.
func NewLinePrompter(in io.Reader, out io.Writer) LinePrompter {
	return LinePrompter{in: bufio.NewReader(in), out: out}
}

var errNoAnswer = errors.New("input ended before an answer was given")

// Ask prints question and returns the answer without its line ending.
func (p LinePrompter) Ask(question string) (string, error) {
	if _, err := fmt.Fprint(p.out, question); err != nil {
		return "", err
	}
	line, err := p.in.ReadString('\n')
	if errors.Is(err, io.EOF) && line == "" {
		return "", errNoAnswer
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// NewOpener returns a function that hands a file to openCommand, like
// xdg-open, which shows it in the desktop's default viewer.
func NewOpener(openCommand string) func(path string) error {
	return func(path string) error {
		if out, err := exec.Command(openCommand, path).CombinedOutput(); err != nil {
			return fmt.Errorf("%s %s: %w: %s", openCommand, path, err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}

// NewEditor returns a function that opens a file in editorCommand (the value
// of $EDITOR, which may carry arguments like "code -w") and waits for it to
// close. An empty command falls back to vi.
func NewEditor(editorCommand string) func(path string) error {
	fields := strings.Fields(editorCommand)
	if len(fields) == 0 {
		fields = []string{"vi"}
	}
	return func(path string) error {
		cmd := exec.Command(fields[0], append(fields[1:], path)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("editor %q: %w", strings.Join(fields, " "), err)
		}
		return nil
	}
}
