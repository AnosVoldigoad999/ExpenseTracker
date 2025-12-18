/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "lists out expenses",
	Long: `lists out expenses, takes one flag:
		--category=category (defaults to "") e.g et list --category="food"`,
	Run: func(cmd *cobra.Command, args []string) {
		if category == "" {
			fmt.Println("Expense list")
		} else {
			fmt.Printf("Expense list filtered by %s \n", category)
		}
		fmt.Println("------------------------------")
		listExpenses()
	},
}

func listExpenses() {
	file, err := os.ReadFile("expenses.json")
	if err == nil {
		json.Unmarshal(file, &expenses)
	}

	for _, expense := range expenses {
		if category == "" { //if theres no category, print everything
			id := expense.ID
			date := expense.DATE
			desc := expense.DESCRIPTION
			amount := expense.AMOUNT
			cat := expense.CATEGORY
			fmt.Printf("# %d  %s  %s  %s  $%s \n", id, date, desc, cat, amount)
		} else { //if theres a category, print according to the category
			id := expense.ID
			date := expense.DATE
			desc := expense.DESCRIPTION
			amount := expense.AMOUNT
			cat := expense.CATEGORY
			if expense.CATEGORY == category {
				fmt.Printf("# %d  %s  %s  %s  $%s \n", id, date, desc, cat, amount)
			}
		}
	}
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVarP(&category, "category", "c", "", "Category to filter by")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
