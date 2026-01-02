package main

type ReportPrinter interface {
	execute(ep *ExpenseReport)
}
