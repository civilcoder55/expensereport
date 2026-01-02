package main

type ExpenseReport struct {
	Expenses []Expense
	Printer  ReportPrinter
}

func (er *ExpenseReport) Print() {
	er.Printer.execute(er)
}
