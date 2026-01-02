package main

import (
	"fmt"
	"time"
)

const (
	CHECKED_MARKER   = "X"
	UNCHECKED_MARKER = " "
)

type ExpenseType struct {
	name                 string
	IsMeal               bool
	OverExpenseThreshold int
}

var (
	Dinner    = ExpenseType{name: "Dinner", IsMeal: true, OverExpenseThreshold: 5000}
	Breakfast = ExpenseType{name: "Breakfast", IsMeal: true, OverExpenseThreshold: 1000}
	CarRental = ExpenseType{name: "Car Rental", IsMeal: false, OverExpenseThreshold: 0}
)

type Expense struct {
	Type   ExpenseType
	Amount int
}

func PrintReport(expenses []Expense) {
	printHeader()
	printExpenseLines(expenses)
	printFooter(expenses)
}

func (e Expense) GetName() string {
	return e.Type.name
}

func (e Expense) GetOverExpenseMarker() string {
	if e.Type.OverExpenseThreshold > 0 && e.Amount > e.Type.OverExpenseThreshold {
		return CHECKED_MARKER
	}
	return UNCHECKED_MARKER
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
