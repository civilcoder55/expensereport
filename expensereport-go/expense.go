package main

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

func (e Expense) GetName() string {
	return e.Type.name
}

func (e Expense) GetOverExpenseMarker() string {
	if e.Type.OverExpenseThreshold > 0 && e.Amount > e.Type.OverExpenseThreshold {
		return CHECKED_MARKER
	}
	return UNCHECKED_MARKER
}
