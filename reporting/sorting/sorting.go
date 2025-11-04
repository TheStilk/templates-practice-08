package sorting

import (
	"fmt"
	"sort"
	"strings"

	"prac08/decorator"
	"prac08/reports"
)

type SortingDecorator struct {
	decorator.ReportDecorator
	by string
}

func NewSortingDecorator(r reports.IReport, by string) SortingDecorator {
	return SortingDecorator{
		ReportDecorator: decorator.NewReportDecorator(r),
		by:              by,
	}
}

func (s SortingDecorator) Generate() string {
	data := s.ReportDecorator.Generate()
	entries := strings.Split(data, ";")
	switch s.by {
	case "amount":
		sort.Slice(entries, func(i, j int) bool {
			var ai, aj float64
			fmt.Sscanf(entries[i], "Sales Report: [ID:%*d,Amount:%f", &ai)
			fmt.Sscanf(entries[j], "Sales Report: [ID:%*d,Amount:%f", &aj)
			return ai < aj
		})
	case "date":
		sort.Slice(entries, func(i, j int) bool {
			var di, dj string
			fmt.Sscanf(entries[i], "Sales Report: [ID:%*d,Amount:%*f,Date:%s", &di)
			fmt.Sscanf(entries[j], "Sales Report: [ID:%*d,Amount:%*f,Date:%s", &dj)
			return di < dj
		})
	}
	return strings.Join(entries, ";")
}
