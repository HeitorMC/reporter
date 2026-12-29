package mcpserver

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/HeitorMC/reporter/internal/month"
	"github.com/HeitorMC/reporter/internal/report"
)

var writePDFTool = &mcp.Tool{
	Name:        "write_pdf",
	Description: "Write one month's report as the A4 PDF, named YYYY-MM_<file_name>.pdf inside the client folder. Fails while the month has unanswered pontos facultativos. Says what it would write unless confirm is true.",
}

// WritePDFInput picks the month.
type WritePDFInput struct {
	MonthInput
	confirmInput
}

func (t tools) writePDF(_ context.Context, _ *mcp.CallToolRequest, in WritePDFInput) (*mcp.CallToolResult, WriteResult, error) {
	m, err := t.loadMonth(in.Month)
	if err != nil {
		return nil, WriteResult{}, err
	}
	r, err := buildReport(m.input)
	if err != nil {
		return nil, WriteResult{}, err
	}
	path, err := t.pdfPath(m)
	if err != nil {
		return nil, WriteResult{}, err
	}
	res, err := t.offerPDF(in.Confirm, path, m, r)
	return nil, res, err
}

// offerPDF says what it would write, and writes it only when confirm is set.
func (t tools) offerPDF(confirm bool, path string, m loadedMonth, r report.Report) (WriteResult, error) {
	res := WriteResult{Changes: []Change{{File: t.relative(path), Summary: []string{"write the " + m.input.Month.Format("January 2006") + " report"}}}, Next: nextShow}
	if !confirm {
		return res, nil
	}
	if err := t.deps.WritePDF(path, r, m.cfg); err != nil {
		return WriteResult{}, err
	}
	res.Applied, res.Next = true, nextWritten
	return res, nil
}

func buildReport(in report.Input) (report.Report, error) {
	if pending := report.Unanswered(in); len(pending) > 0 {
		var days []string
		for _, d := range pending {
			days = append(days, d.Date.Format("2006-01-02")+" "+d.Name)
		}
		return report.Report{}, fmt.Errorf("answer the pontos facultativos first (answer_ponto): %s", strings.Join(days, ", "))
	}
	return report.Build(in)
}

// pdfPath keeps the PDF inside the client folder, whatever file_name says.
func (t tools) pdfPath(m loadedMonth) (string, error) {
	dir := filepath.Dir(t.deps.Files.Config)
	path := filepath.Join(dir, month.PDFName(m.input.Month, m.cfg))
	if rel, err := filepath.Rel(dir, path); err != nil || rel != filepath.Base(path) {
		return "", fmt.Errorf("the PDF name %q would land outside the client folder", month.PDFName(m.input.Month, m.cfg))
	}
	return path, nil
}
