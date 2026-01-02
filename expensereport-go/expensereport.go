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
	total := 0
	mealExpenses := calculateTotalMealExpenses(expenses)

	fmt.Printf("Expenses %s\n", time.Now().Format("2006-01-02"))

	for _, expense := range expenses {
		var mealOverExpensesMarker string
		if expense.Type == Dinner && expense.Amount > 5000 || expense.Type == Breakfast && expense.Amount > 1000 {
			mealOverExpensesMarker = "X"
		} else {
			mealOverExpensesMarker = " "
		}

		fmt.Printf("%s\t%d\t%s\n", expense.Name(), expense.Amount, mealOverExpensesMarker)
		total += expense.Amount
	}

	fmt.Printf("Meal expenses: %d\n", mealExpenses)
	fmt.Printf("Total expenses: %d\n", total)
}

func (e Expense) Name() string {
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

func calculateTotalMealExpenses(expenses []Expense) int {
	total := 0
	for _, expense := range expenses {
		if expense.Type == Dinner || expense.Type == Breakfast {
			total += expense.Amount
		}
	}
	return total
}
