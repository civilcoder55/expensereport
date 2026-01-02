package main

import (
	"fmt"
	"time"
)

type ConsolePrinter struct{}

func (c *ConsolePrinter) execute(ep *ExpenseReport) {
	c.printHeader()
	c.printExpenseLines(ep.Expenses)
	c.printFooter(ep.Expenses)
}

func (c *ConsolePrinter) printHeader() {
	fmt.Printf("Expenses %s\n", time.Now().Format("2006-01-02"))
}

func (c *ConsolePrinter) printExpenseLines(expenses []Expense) {
	for _, expense := range expenses {
		fmt.Printf("%s\t%d\t%s\n", expense.GetName(), expense.Amount, expense.GetOverExpenseMarker())
	}
}

func (c *ConsolePrinter) printFooter(expenses []Expense) {
	fmt.Printf("Meal expenses: %d\n", calculateTotalMealExpenses(expenses))
	fmt.Printf("Total expenses: %d\n", calculateTotalExpenses(expenses))
}
