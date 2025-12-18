/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "used to update expense",
	Long: `used to update expense , takes 4 flags(all four at once or any combination):
	--id=id,
	--description=description
	--amount=amount
	--category=category e.g et update --id=0 --description="new description" --amount=200 --category=food
	`,
	Run: func(cmd *cobra.Command, args []string) {
		updateExpense()
		checkBudget()
	},
}

func updateExpense() {
	if id != "" {
		newId, _ := strconv.Atoi(id) //converts passed id to int
		file, err := os.ReadFile("expenses.json")
		if err == nil {
			json.Unmarshal(file, &expenses)

			if description != "" {
				expenses[newId].DESCRIPTION = description
			}

			if amount != "" {
				expenses[newId].AMOUNT = amount
			}

			if category != "" {
				expenses[newId].CATEGORY = category
			}

			if description == "" && amount == "" && category == "" {
				fmt.Println("Nothing to update!")
				return
			}

			expenses[newId].DATE = time.Now().Format("2006-01-02") //sets date to current date

			updated, _ := json.MarshalIndent(expenses, "", " ")
			os.WriteFile("expenses.json", updated, 0644)
			fmt.Printf("Expense with id %d updated", newId)
		} else {
			fmt.Println("There was a problem when reading the expenses file", err)
		}
	} else {
		fmt.Println("invalid id")
	}
}

func init() {
	rootCmd.AddCommand(updateCmd)
	updateCmd.Flags().StringVarP(&id, "id", "i", "", "id to update")
	updateCmd.Flags().StringVarP(&description, "description", "d", "", "new description")
	updateCmd.Flags().StringVarP(&amount, "amount", "a", "", "new amount")
	updateCmd.Flags().StringVarP(&category, "category", "c", "", "new category")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// updateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// updateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
