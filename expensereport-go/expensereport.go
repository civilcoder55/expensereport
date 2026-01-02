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

func calculateTotalMealExpenses(expenses []Expense) int {
	total := 0
	for _, expense := range expenses {
		if expense.Type.IsMeal {
			total += expense.Amount
		}
	}
	return total
}

func calculateTotalExpenses(expenses []Expense) int {
	total := 0
	for _, expense := range expenses {
		total += expense.Amount
	}
	return total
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
