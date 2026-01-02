package main

func PrintReport(expenses []Expense) {
	expenseReport := &ExpenseReport{Expenses: expenses, Printer: &ConsolePrinter{}}
	expenseReport.Print()
}
