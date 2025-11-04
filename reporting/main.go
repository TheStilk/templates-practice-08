package main

import (
	"fmt"

	"prac08/export"
	"prac08/filters"
	"prac08/reports"
	"prac08/sorting"
)

func main() {
	var report reports.IReport
	sales := reports.SalesReport{}
	report = filters.NewDateFilterDecorator(sales, "2025-11-01", "2025-11-02")
	report = sorting.NewSortingDecorator(report, "amount")
	report = export.NewCsvExportDecorator(report)
	fmt.Println(report.Generate())

	fmt.Println()

	var userReport reports.IReport
	user := reports.UserReport{}
	userReport = export.NewPdfExportDecorator(user)
	fmt.Println(userReport.Generate())
}
