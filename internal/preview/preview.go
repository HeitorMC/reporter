// Package preview draws the report in the terminal, so the author can check
// it before the PDF is written.
package preview

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"

	"reporter/internal/report"
)

// Render writes the title, the month, both tables and then each warning.
func Render(w io.Writer, r report.Report, title string, warnings []string) error {
	style := lipgloss.NewRenderer(w)
	var out strings.Builder
	fmt.Fprintf(&out, "%s\n%s\n\n", style.NewStyle().Bold(true).Render(title), r.Month.Format("January 2006"))
	fmt.Fprintf(&out, "Hours Worked Report\n%s\n\n", workedTable(style, r.Worked))
	fmt.Fprintf(&out, "Hours Off Report\n%s\n", offTable(style, r.Off))
	for _, warning := range warnings {
		fmt.Fprintf(&out, "\nWarning: %s\n", warning)
	}
	_, err := io.WriteString(w, out.String())
	return err
}

func workedTable(style *lipgloss.Renderer, rows []report.WorkedRow) string {
	t := newTable(style, []int{1, 2}, "Name", "Worked days", "Worked Hours")
	for _, row := range rows {
		t.Row(row.Name, strconv.Itoa(row.Days), strconv.Itoa(row.Hours))
	}
	return t.Render()
}

func offTable(style *lipgloss.Renderer, rows []report.OffRow) string {
	if len(rows) == 0 {
		return "No hours off this month."
	}
	t := newTable(style, []int{2, 3}, "Name", "Description", "Days", "Hours")
	for _, row := range rows {
		t.Row(row.Name, strings.Join(row.Reasons, "\n"), strconv.Itoa(row.Days), strconv.Itoa(row.Hours))
	}
	return t.Render()
}

// newTable makes a bordered table whose numberColumns are aligned right, like
// the PDF.
func newTable(style *lipgloss.Renderer, numberColumns []int, headers ...string) *table.Table {
	cell := style.NewStyle().Padding(0, 1)
	return table.New().
		Border(lipgloss.NormalBorder()).
		BorderRow(true).
		Headers(headers...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row != table.HeaderRow && slices.Contains(numberColumns, col) {
				return cell.Align(lipgloss.Right)
			}
			return cell
		})
}
