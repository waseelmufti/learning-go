package main

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"time"
)

const FILE_NAME = "expenses.json"

type Expense struct {
	ID string 	`json:"id"`
	Description string `json:"description"`
	Amount float64 `json:"amount"`
	Date string `json:"date"`
	Category string `json:"category"`
}

func loadExpenses() ([]Expense, error){
	data, err := os.ReadFile(FILE_NAME)
	if err != nil {
		if os.IsNotExist(err) {
			return []Expense{}, nil
		}

		return nil, err
	}

	if len(data) == 0 {
		return []Expense{}, nil
	}

	var expenses []Expense
	err = json.Unmarshal(data, &expenses)

	return expenses, err
}

func saveExpenses(expenses []Expense) error {
	data, err := json.MarshalIndent(expenses, "", "")
	if err != nil {
		return err
	}
	return os.WriteFile(FILE_NAME, data, 0644)
}

func _printExpenses(){
	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	if len(expenses) == 0 {
		fmt.Println("No expenses found.")
		return
	}

	var total float64
	fmt.Println("ID         | Date       | Category   | Amount   | Description")
	fmt.Println("-----------+------------+------------+----------+----------------")
	for _, e := range expenses {
		fmt.Printf("%-3s | %-10s | %-10s | $%-7.2f | %s\n", e.ID, e.Date, e.Category, e.Amount, e.Description)
		total += e.Amount
	}
	fmt.Printf("\nTotal Spent: $%.2f\n", total)
}

func _addExpense(description string, amount float64, date string, category string) {
	if amount <= 0 {
		fmt.Println("Amount must be greater than 0")
		os.Exit(1)
	}

	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	newExpense := Expense{
		ID:          fmt.Sprintf("%d", time.Now().Unix()),
		Description: description,
		Amount:      amount,
		Date:        date,
		Category:    category,
	}
	expenses = append(expenses, newExpense)
	err = saveExpenses(expenses)
	if err != nil {
		fmt.Println("Error saving expenses:", err)
		os.Exit(1)
	}
	fmt.Println("Expense added successfully!")
}

func _updateExpense(id string, description string, amount float64, date string, category string) {
	if id == "" || reflect.TypeOf(id).Kind() != reflect.String {
		fmt.Println("ID must be a non-empty string")
		os.Exit(1)
	}

	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	idx := _findExpenseIndexByID(id)

	if idx == -1 {
		fmt.Println("Expense not found")
		os.Exit(1)
	}

	expense := &expenses[idx]

	if expense == nil {
		fmt.Println("Expense not found")
		os.Exit(1)
	}

	if description != "" {
		expense.Description = description
	}

	if amount > 0 {
		expense.Amount = amount
	}

	if date != "" {
		expense.Date = date
	}
	if category != "" {
		expense.Category = category
	}

	err = saveExpenses(expenses)
	if err != nil {
		fmt.Println("Error saving expenses:", err)
		os.Exit(1)
	}
	fmt.Println("Expense updated successfully!")
}

func _deleteExpense(id string) {
	if id == "" || reflect.TypeOf(id).Kind() != reflect.String {
		fmt.Println("ID must be a non-empty string")
		os.Exit(1)
	}

	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	idx := _findExpenseIndexByID(id)

	if idx == -1 {
		fmt.Println("Expense not found")
		os.Exit(1)
	}

	expenses = append(expenses[:idx], expenses[idx+1:]...)
	err = saveExpenses(expenses)
	if err != nil {
		fmt.Println("Error saving expenses:", err)
		os.Exit(1)
	}
	fmt.Println("Expense deleted successfully!")
}
func _getExpenseByID(id string) (*Expense, int) {
	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	for i, e := range expenses {
		if e.ID == id {
			return &e, i
		}
	}
	return nil, -1
}

func _findExpenseIndexByID(id string) int {
	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	for i, e := range expenses {
		if e.ID == id {
			return i
		}
	}
	return -1
}

func _generateReport() {
	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	var categoryTotals = make(map[string]float64)
	var total float64 = 0
	for _, e := range expenses {
		categoryTotals[e.Category] += e.Amount
		total += e.Amount
	}

	keys := slices.Collect(maps.Keys(categoryTotals))

	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(categoryTotals[b], categoryTotals[a])
	})

	fmt.Println("Category   | Total Amount")
	fmt.Println("-----------+-------------")
	for _, category := range keys {
		fmt.Printf("%-10s | $%-10.2f\n", category, categoryTotals[category])
	}
	fmt.Println("-----------+-------------")
	fmt.Printf("Total      | $%-10.2f\n", total)
}
func _printHelp() {
	fmt.Println("Usage: go run expens_tracker.go <add|list|update|delete|report|help> [arguments]")
	fmt.Println("\nCommands:")
	fmt.Println("  add      - Add a new expense with description, amount, date, and category")
	fmt.Println("  list     - List all expenses")
	fmt.Println("  update   - Update an existing expense by ID with new description, amount, date, or category")
	fmt.Println("  delete   - Delete an expense by ID")
	fmt.Println("  report   - Generate a report of expenses by category")
	fmt.Println("  help     - Show this help message")
}
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run expens_tracker.go <add|list|update|delete|report|help> [arguments]")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
		case "list":
			_printExpenses()
		case "add":
			addCmd := flag.NewFlagSet("add", flag.ExitOnError)
			description := addCmd.String("description", "", "Description of the expense")
			amount := addCmd.Float64("amount", 0, "Amount of the expense")
			date := addCmd.String("date", "", "Date of the expense")
			category := addCmd.String("category", "", "Category of the expense")
			addCmd.Parse(os.Args[2:])

			_addExpense(*description, *amount, *date, *category)
		case "update":
			updateCmd := flag.NewFlagSet("update", flag.ExitOnError)
			id := updateCmd.String("id", "", "ID of the expense to update")
			description := updateCmd.String("description", "", "Description of the expense")
			amount := updateCmd.Float64("amount", 0, "Amount of the expense")
			date := updateCmd.String("date", "", "Date of the expense")
			category := updateCmd.String("category", "", "Category of the expense")
			updateCmd.Parse(os.Args[2:])
			_updateExpense(*id, *description, *amount, *date, *category)
		case "delete":
			deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
			id := deleteCmd.String("id", "", "ID of the expense to delete")
			deleteCmd.Parse(os.Args[2:])
			_deleteExpense(*id)
		case "report":
			_generateReport()
		case "help":
			_printHelp()
		default:
			fmt.Println("Unknown command:", command)
	}
}