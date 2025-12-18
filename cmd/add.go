/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "adds a new expense",
	Long: `adds a new expense(creates expenses.json in current directory if there isnt one already), requires three flags:
	 --description="description of your expense" ,
	 --amount=amount and
	 --category="category of expense"(defaults to miscellaneous) e.g et add --description="buy some food" --category="food"`,
	Run: func(cmd *cobra.Command, args []string) {
		AddExpense()
		checkBudget()
		fmt.Printf("# Expense added successfully (ID: %d)", newID)
	},
}

var description string
var amount string
var expenses []Expense
var newID int
var category string

func AddExpense() {
	file, err := os.ReadFile("expenses.json")
	if err == nil {
		json.Unmarshal(file, &expenses) //if the file exists, save to expenses (turns it to a slice)
	} else {
		fmt.Println("Expenses.json missing, creating file...") //if not, print this (itll eventually create the file)
	}

	newID = len(expenses) //so the new expense's id would be the same as its index
	if category != "" {   //if user enters a value for the category flag
		expenses = append(expenses, Expense{
			ID:          newID,
			DATE:        time.Now().Format("2006-01-02"),
			DESCRIPTION: description,
			AMOUNT:      amount,
			CATEGORY:    category,
		})
	} else { //if not
		expenses = append(expenses, Expense{
			ID:          newID,
			DATE:        time.Now().Format("2006-01-02"),
			DESCRIPTION: description,
			AMOUNT:      amount,
			CATEGORY:    "miscellaneous",
		})
	}
	updated, err := json.MarshalIndent(expenses, "", " ") //properly format and save to updated
	if err == nil {
		os.WriteFile("expenses.json", updated, 0644) //write to expenses.json with these permissions
	} else {
		fmt.Println("something went wrong, sorry")
	}

}

func checkBudget() { //checks if the user has exceeded their budget
	file, _ := os.ReadFile("budgets.json") //gets budgets file
	json.Unmarshal(file, &budgets)         //saves to budgets
	total := 0                             //initializes total
	//amountToInt, _ := strconv.Atoi(amount)
	date := time.Now().Format("2006-01-02")             //gets current date in order to get current month
	mon, _ := time.Parse("2006-1-2", date)              //uses previously gotten date to get current month
	monToLower := strings.ToLower(mon.Month().String()) //converts gotten month to lowercase and saves to monToLower
	gottenBudget := budgets[monToLower]                 //gets the value at the "monToLower" key(budgets is a map)
	for _, expense := range expenses {                  //uses a loop to add up all the expenses for the current month(the value for the new expense is also added because its now a part of expenses)
		exMon, _ := time.Parse("2006-01-02", expense.DATE) //gets the month from the date the expense was created
		if exMon.Month() == mon.Month() {                  //if the months are the same
			expenseAmount, _ := strconv.Atoi(expense.AMOUNT) //convert amount to an int
			total += expenseAmount                           //and add to total
		}
	}
	//total += amountToInt
	if gottenBudget != "" { //if theres a budget at budgets[monToLower]
		gottenBudget, _ := strconv.Atoi(gottenBudget) //convert the budget to an int
		switch total >= gottenBudget {                //checks if the total calculated is more than or equal to the budget
		case true:
			fmt.Println("Budget exceeded!")
		case false:
			fmt.Println("Budget not exceeded....yet")
		default:
			fmt.Println("Idk man..")
		}
	} else {
		fmt.Println("No budget set for this month")
		return
	}
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&description, "description", "d", "Some random expense", "A description of the expense")
	addCmd.Flags().StringVarP(&amount, "amount", "a", "0", "Amount")
	addCmd.Flags().StringVarP(&category, "category", "c", "miscellaneous", "category of expense")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
