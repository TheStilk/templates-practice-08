package filters

import (
	"fmt"
	"strings"

	"prac08/decorator"
	"prac08/reports"
)

type DateFilterDecorator struct {
	decorator.ReportDecorator
	start, end string
}

func NewDateFilterDecorator(r reports.IReport, start, end string) DateFilterDecorator {
	return DateFilterDecorator{
		ReportDecorator: decorator.NewReportDecorator(r),
		start:           start,
		end:             end,
	}
}

func (d DateFilterDecorator) Generate() string {
	data := d.ReportDecorator.Generate()
	entries := strings.Split(data, ";")
	var filtered []string
	for _, entry := range entries {
		if strings.Contains(entry, d.start) || strings.Contains(entry, d.end) {
			filtered = append(filtered, entry)
		}
	}
	return strings.Join(filtered, ";")
}

type AmountFilterDecorator struct {
	decorator.ReportDecorator
	min, max float64
}

func NewAmountFilterDecorator(r reports.IReport, min, max float64) AmountFilterDecorator {
	return AmountFilterDecorator{
		ReportDecorator: decorator.NewReportDecorator(r),
		min:             min,
		max:             max,
	}
}

func (a AmountFilterDecorator) Generate() string {
	data := a.ReportDecorator.Generate()
	entries := strings.Split(data, ";")
	var filtered []string
	for _, entry := range entries {
		var amount float64
		if _, err := fmt.Sscanf(entry, "Sales Report: [ID:%*d,Amount:%f", &amount); err == nil {
			if amount >= a.min && amount <= a.max {
				filtered = append(filtered, entry)
			}
		}
	}
	return strings.Join(filtered, ";")
}
