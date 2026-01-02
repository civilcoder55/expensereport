package main

import (
	"fmt"
	"time"
)

type ExpenseType int

const (
	Dinner ExpenseType = iota + 1
	Breakfast
	CarRental
)

type Expense struct {
	Type   ExpenseType
	Amount int
}

func PrintReport(expenses []Expense) {
	fmt.Printf("Expenses %s\n", time.Now().Format("2006-01-02"))

	printExpenseLines(expenses)

	fmt.Printf("Meal expenses: %d\n", calculateTotalMealExpenses(expenses))
	fmt.Printf("Total expenses: %d\n", calculateTotalExpenses(expenses))
}

func (e Expense) GetName() string {
	switch e.Type {
	case Dinner:
		return "Dinner"
	case Breakfast:
		return "Breakfast"
	case CarRental:
		return "Car Rental"
	default:
		return ""
	}
}

func (e Expense) GetOverExpenseMarker() string {
	if e.Type == Dinner && e.Amount > 5000 || e.Type == Breakfast && e.Amount > 1000 {
		return "X"
	}
	return " "
}

func calculateTotalMealExpenses(expenses []Expense) int {
	total := 0
	for _, expense := range expenses {
		if expense.Type == Dinner || expense.Type == Breakfast {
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
