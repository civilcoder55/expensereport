package main

import (
	"fmt"
	"time"
)

func PrintReport(expenses []Expense) {
	printHeader()
	printExpenseLines(expenses)
	printFooter(expenses)
}

func printExpenseLines(expenses []Expense) {
	for _, expense := range expenses {
		fmt.Printf("%s\t%d\t%s\n", expense.GetName(), expense.Amount, expense.GetOverExpenseMarker())
	}
}

func printHeader() {
	fmt.Printf("Expenses %s\n", time.Now().Format("2006-01-02"))
}

func printFooter(expenses []Expense) {
	fmt.Printf("Meal expenses: %d\n", calculateTotalMealExpenses(expenses))
	fmt.Printf("Total expenses: %d\n", calculateTotalExpenses(expenses))
}
