package main

import (
	"fmt"
	"time"
)

type ExpenseType struct {
	name   string
	IsMeal bool
}

var (
	Dinner    = ExpenseType{name: "Dinner", IsMeal: true}
	Breakfast = ExpenseType{name: "Breakfast", IsMeal: true}
	CarRental = ExpenseType{name: "Car Rental", IsMeal: false}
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
	return e.Type.name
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
