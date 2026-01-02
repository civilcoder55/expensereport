package main

import (
	"bytes"
	"io"
	"os"
	"testing"
	"time"
)

func captureStdout(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	_ = w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	os.Stdout = old

	return buf.String()
}

func TestPrintReport(t *testing.T) {
	expenses := []Expense{
		{Type: Dinner, Amount: 6000},
		{Type: Breakfast, Amount: 1500},
		{Type: CarRental, Amount: 4000},
		{Type: Dinner, Amount: 3000},
	}

	result := captureStdout(func() {
		PrintReport(expenses)
	})

	expected := `Expenses ` + time.Now().Format("2006-01-02") + `
Dinner	6000	X
Breakfast	1500	X
Car Rental	4000	 
Dinner	3000	 
Meal expenses: 10500
Total expenses: 14500
`

	if result != expected {
		t.Errorf("Result was incorrect, got: %q, expected: %q.", result, expected)
	}

}
