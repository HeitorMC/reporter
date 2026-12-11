package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HeitorMC/reporter/internal/calendar"
	"github.com/HeitorMC/reporter/internal/report"
)

var september = report.Report{
	Month:  calendar.Date(2026, time.September, 1),
	Worked: []report.WorkedRow{{Name: "Ana Souza", Days: 21, Hours: 168}, {Name: "Diego Rocha", Days: 19, Hours: 152}},
	Off: []report.OffRow{
		{Name: "Ana Souza", Reasons: []string{"Dia da Independência (07/sep)"}, Days: 1, Hours: 8},
		{Name: "Diego Rocha", Reasons: []string{"PTO (04/sep)", "Nossa Senhora da Graça (08/sep)"}, Days: 2, Hours: 16},
	},
}

func TestWriteDrawsBothTables(t *testing.T) {
	path := writeSeptember(t, EmbeddedFonts())
	text := pdftotext(t, path)
	for _, want := range []string{
		"Acme Software - Globex LLC", "September 2026", "Hours Worked Report", "Hours Off Report",
		"Diego Rocha", "19", "152", "PTO (04/sep)", "Nossa Senhora da Graça (08/sep)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q:\n%s", want, text)
		}
	}
}

func TestWriteMakesOneA4Page(t *testing.T) {
	content, err := os.ReadFile(writeSeptember(t, EmbeddedFonts()))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(content, []byte("%PDF-")) || bytes.Count(content, []byte("/Type /Page\n")) != 1 {
		t.Errorf("want one PDF page; got %d bytes starting %q", len(content), content[:min(8, len(content))])
	}
	if !bytes.Contains(content, []byte("/MediaBox [0 0 595.28 841.89]")) {
		t.Error("page is not A4 (595.28 x 841.89 pt)")
	}
}

func TestEmbeddedFontIsNamedInThePDF(t *testing.T) {
	if _, err := exec.LookPath("pdffonts"); err != nil {
		t.Skip("pdffonts (poppler-utils) is not installed")
	}
	out, err := exec.Command("pdffonts", writeSeptember(t, EmbeddedFonts())).Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "utf8liberationsans") || !strings.Contains(string(out), "utf8liberationsansB") {
		t.Errorf("pdffonts =\n%s\nwant the regular and bold Liberation Sans", out)
	}
}

func TestWriteRefusesAReportTallerThanThePage(t *testing.T) {
	long := report.Report{Month: calendar.Date(2026, time.December, 1)}
	for i := range 30 {
		name := fmt.Sprintf("Worker %02d", i+1)
		long.Worked = append(long.Worked, report.WorkedRow{Name: name, Days: 22, Hours: 176})
		long.Off = append(long.Off, report.OffRow{Name: name, Reasons: []string{"Natal (25/dec)"}, Days: 1, Hours: 8})
	}
	path := filepath.Join(t.TempDir(), "long.pdf")
	err := Write(path, long, "Acme Software - Globex LLC", EmbeddedFonts())
	if err == nil || !strings.HasPrefix(err.Error(), "the report is too long for one A4 page: it ends at ") {
		t.Fatalf("error = %v", err)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("a PDF was written anyway: %v", statErr)
	}
}

func TestLoadFontsNamesTheMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "Arial.ttf")
	_, err := LoadFonts("Arial", missing, missing)
	if err == nil || !strings.HasPrefix(err.Error(), "font Arial: open "+missing) {
		t.Errorf("error = %v, want it to name the font and the file", err)
	}
}

func TestEmbeddedFontsAreTrueType(t *testing.T) {
	fonts := EmbeddedFonts()
	trueType := []byte{0, 1, 0, 0}
	if !bytes.HasPrefix(fonts.Regular, trueType) || !bytes.HasPrefix(fonts.Bold, trueType) {
		t.Error("embedded fonts are not TrueType files")
	}
}

func TestRowGrowsWithItsLines(t *testing.T) {
	p := newPage(EmbeddedFonts())
	bottom := p.row(100, offColumns, []string{"Diego Rocha", "a\nb\nc", "3", "24"})
	if want := 100 + rowHeight + 2*lineHeight; bottom != want {
		t.Errorf("bottom = %.2f, want %.2f", bottom, want)
	}
}

const longName = "Emancipação Política do Município de Florianópolis (23/mar)"

func TestWrapKeepsLongTextInsideItsColumn(t *testing.T) {
	p := newPage(EmbeddedFonts())
	description := offColumns[1]
	lines := p.wrap(description, longName)
	if len(lines) < 2 {
		t.Fatalf("wrap = %q, want the long name on two or more lines", lines)
	}
	for _, line := range lines {
		if w := p.doc.GetStringWidth(line); w > description.width-2*cellPadX {
			t.Errorf("line %q is %.1fpt wide, more than the %.1fpt inside the column", line, w, description.width-2*cellPadX)
		}
	}
	if got := strings.Join(lines, " "); got != longName {
		t.Errorf("wrapped text = %q, want every word kept", got)
	}
}

func TestWrapLeavesShortAndEmptyCellsOnOneLine(t *testing.T) {
	p := newPage(EmbeddedFonts())
	for _, cell := range []string{"", "PTO (04/sep)"} {
		if got := p.wrap(offColumns[1], cell); len(got) != 1 || got[0] != cell {
			t.Errorf("wrap(%q) = %q", cell, got)
		}
	}
}

func TestRowGrowsWithWrappedLines(t *testing.T) {
	p := newPage(EmbeddedFonts())
	lines := len(p.wrap(offColumns[1], longName))
	bottom := p.row(100, offColumns, []string{"Diego Rocha", longName, "1", "8"})
	if want := 100 + rowHeight + float64(lines-1)*lineHeight; bottom != want {
		t.Errorf("bottom = %.2f, want %.2f for %d lines", bottom, want, lines)
	}
}

func TestLongDescriptionStaysOutOfTheNumberColumns(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext (poppler-utils) is not installed")
	}
	r := september
	r.Off = []report.OffRow{{Name: "Diego Rocha", Reasons: []string{longName}, Days: 1, Hours: 8}}
	path := filepath.Join(t.TempDir(), "march.pdf")
	if err := Write(path, r, "Acme Software - Globex LLC", EmbeddedFonts()); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("pdftotext", "-bbox", path, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	daysColumn := left + offColumns[0].width + offColumns[1].width
	for _, word := range []string{"Florianópolis", "(23/mar)"} {
		if xMax := wordRight(t, string(out), word); xMax > daysColumn {
			t.Errorf("%q ends at %.1fpt, inside the Days column (from %.1fpt)", word, xMax, daysColumn)
		}
	}
}

// wordRight returns the right edge of word in pdftotext -bbox output.
func wordRight(t *testing.T, bbox, word string) float64 {
	t.Helper()
	for line := range strings.SplitSeq(bbox, "\n") {
		if !strings.Contains(line, ">"+word+"<") {
			continue
		}
		var xMin, yMin, xMax float64
		if _, err := fmt.Sscanf(line[strings.Index(line, "xMin"):], `xMin="%f" yMin="%f" xMax="%f"`, &xMin, &yMin, &xMax); err != nil {
			t.Fatalf("reading %q: %v", line, err)
		}
		return xMax
	}
	t.Fatalf("%q not found in the PDF", word)
	return 0
}

func TestHeaderIsLeftAligned(t *testing.T) {
	for _, col := range leftAligned(workedColumns) {
		if col.right {
			t.Fatal("header column aligned right")
		}
	}
	if !workedColumns[1].right {
		t.Error("leftAligned changed the columns it was given")
	}
}

func writeSeptember(t *testing.T, fonts Fonts) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "2026-09_Globex.pdf")
	if err := Write(path, september, "Acme Software - Globex LLC", fonts); err != nil {
		t.Fatal(err)
	}
	return path
}

func pdftotext(t *testing.T, path string) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext (poppler-utils) is not installed")
	}
	out, err := exec.Command("pdftotext", "-layout", path, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
