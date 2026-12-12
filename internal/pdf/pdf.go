// Package pdf draws the report as the one-page A4 PDF the boss receives. The
// sizes and positions below were measured from the hand-made Google Docs
// export (pdftotext -bbox-layout), so the generated PDF lines up with it.
package pdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"

	"github.com/HeitorMC/reporter/internal/report"
)

const (
	titleSize   = 12.0
	textSize    = 10.0
	headingSize = 15.0

	left = 72.0
	// pageBottom is A4's height minus the same 72pt margin as the top.
	pageBottom = 841.89 - 72
	titleTop   = 72.39
	monthTop   = 88.20

	// Gaps from the top of a heading to the top of its table, and from the
	// bottom of the first table to the top of the second heading.
	headingToTable  = 38.29
	tableToHeading  = 28.70
	firstHeadingTop = 114.81

	rowHeight  = 22.75
	cellPadX   = 5.25
	cellPadY   = 5.79
	lineHeight = 11.5
	borderSize = 0.75

	// ascent places text the way Google Docs does: a line's top edge is this
	// fraction of the font size above its baseline (Arial's ascender).
	ascent = 0.905
)

type column struct {
	width float64
	right bool
}

var (
	workedColumns = []column{{270, false}, {83.25, true}, {97.5, true}}
	offColumns    = []column{{168.75, false}, {169.5, false}, {52.5, true}, {60.75, true}}
)

// Write draws r under title and saves it to path.
func Write(path string, r report.Report, title string, fonts Fonts) error {
	p := newPage(fonts)
	p.header(title, r.Month.Format("January 2006"))
	bottom := p.section(firstHeadingTop, "Hours Worked Report", workedColumns, workedRows(r.Worked))
	bottom = p.section(bottom+tableToHeading, "Hours Off Report", offColumns, offRows(r.Off))
	// Rows past the page's edge would be cut without a sign
	// (202612071255-list-time-off-as-one-line-per-period).
	if bottom > pageBottom {
		return fmt.Errorf("the report is too long for one A4 page: it ends at %.0fpt, past the bottom margin at %.0fpt", bottom, pageBottom)
	}
	if err := p.doc.OutputFileAndClose(path); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

// page is the single A4 page being drawn. family is named after the font, so
// pdffonts shows whether Arial or the fallback was used.
type page struct {
	doc    *fpdf.Fpdf
	family string
}

func newPage(fonts Fonts) page {
	p := page{doc: fpdf.New("P", "pt", "A4", ""), family: strings.ReplaceAll(fonts.Name, " ", "")}
	p.doc.SetAutoPageBreak(false, 0)
	p.doc.AddUTF8FontFromBytes(p.family, "", fonts.Regular)
	p.doc.AddUTF8FontFromBytes(p.family, "B", fonts.Bold)
	p.doc.SetLineWidth(borderSize)
	p.doc.AddPage()
	return p
}

func (p page) header(title, month string) {
	p.text(left, titleTop, "B", titleSize, title)
	p.text(left, monthTop, "", textSize, month)
}

// section draws a heading and its table, whose first row is the header, and
// returns the table's bottom edge.
func (p page) section(top float64, heading string, columns []column, rows [][]string) float64 {
	p.text(left, top, "", headingSize, heading)
	top = p.row(top+headingToTable, leftAligned(columns), rows[0])
	for _, row := range rows[1:] {
		top = p.row(top, columns, row)
	}
	return top
}

// leftAligned is for the header row: the reference left-aligns every header,
// even over a column of numbers.
func leftAligned(columns []column) []column {
	header := slices.Clone(columns)
	for i := range header {
		header[i].right = false
	}
	return header
}

// row draws one table row, as tall as its cell with the most lines, and
// returns its bottom edge.
func (p page) row(top float64, columns []column, cells []string) float64 {
	wrapped := make([][]string, len(columns))
	lines := 1
	for i, col := range columns {
		wrapped[i] = p.wrap(col, cells[i])
		lines = max(lines, len(wrapped[i]))
	}
	height := rowHeight + float64(lines-1)*lineHeight
	x := left
	for i, col := range columns {
		p.doc.Rect(x, top, col.width, height, "D")
		p.cell(x, top, col, wrapped[i])
		x += col.width
	}
	return top + height
}

// wrap splits a cell into the lines it prints: one per "\n", each broken at
// spaces to fit inside the column's padding, so long holiday names never run
// into the next column.
func (p page) wrap(col column, cell string) []string {
	p.doc.SetFont(p.family, "", textSize)
	var lines []string
	for line := range strings.SplitSeq(cell, "\n") {
		split := p.doc.SplitText(line, col.width-2*cellPadX)
		if len(split) == 0 {
			split = []string{""}
		}
		lines = append(lines, split...)
	}
	return lines
}

func (p page) cell(x, top float64, col column, lines []string) {
	for i, line := range lines {
		lineX := x + cellPadX
		if col.right {
			p.doc.SetFont(p.family, "", textSize)
			lineX = x + col.width - cellPadX - p.doc.GetStringWidth(line)
		}
		p.text(lineX, top+cellPadY+float64(i)*lineHeight, "", textSize, line)
	}
}

// text draws s with its top edge at top, the coordinate pdftotext reports.
func (p page) text(x, top float64, style string, size float64, s string) {
	p.doc.SetFont(p.family, style, size)
	p.doc.Text(x, top+ascent*size, s)
}

func workedRows(rows []report.WorkedRow) [][]string {
	cells := [][]string{{"Name", "Worked days", "Worked Hours"}}
	for _, r := range rows {
		cells = append(cells, []string{r.Name, strconv.Itoa(r.Days), strconv.Itoa(r.Hours)})
	}
	return cells
}

func offRows(rows []report.OffRow) [][]string {
	cells := [][]string{{"Name", "Description", "Days", "Hours"}}
	for _, r := range rows {
		cells = append(cells, []string{r.Name, strings.Join(r.Reasons, "\n"), strconv.Itoa(r.Days), strconv.Itoa(r.Hours)})
	}
	return cells
}
