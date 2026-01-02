package main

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
