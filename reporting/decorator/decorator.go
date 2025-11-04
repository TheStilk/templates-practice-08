package decorator

import "prac08/reports"

type ReportDecorator struct {
	report reports.IReport
}

func NewReportDecorator(r reports.IReport) ReportDecorator {
	return ReportDecorator{report: r}
}

func (d ReportDecorator) Generate() string {
	return d.report.Generate()
}
