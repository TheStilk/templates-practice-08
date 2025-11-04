package export

import (
	"strings"

	"prac08/decorator"
	"prac08/reports"
)

type CsvExportDecorator struct {
	decorator.ReportDecorator
}

func NewCsvExportDecorator(r reports.IReport) CsvExportDecorator {
	return CsvExportDecorator{decorator.NewReportDecorator(r)}
}

func (c CsvExportDecorator) Generate() string {
	data := c.ReportDecorator.Generate()
	lines := strings.Split(data, ";")
	var csvLines []string
	for _, line := range lines {
		clean := strings.ReplaceAll(strings.TrimPrefix(line, "Sales Report: "), "[", "")
		clean = strings.ReplaceAll(clean, "]", "")
		clean = strings.ReplaceAll(clean, ",", ",")
		csvLines = append(csvLines, clean)
	}
	return "CSV Export:\n" + strings.Join(csvLines, "\n")
}

type PdfExportDecorator struct {
	decorator.ReportDecorator
}

func NewPdfExportDecorator(r reports.IReport) PdfExportDecorator {
	return PdfExportDecorator{decorator.NewReportDecorator(r)}
}

func (p PdfExportDecorator) Generate() string {
	data := p.ReportDecorator.Generate()
	return "PDF Export:\n" + strings.ReplaceAll(data, ";", "\n")
}
