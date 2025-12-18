/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "deletes an expense",
	Long: `deletes an expense requires one flag
	--id=idofexpense e.g et delete --id=0 (deletes the expense with id of 0)
	`,
	Run: func(cmd *cobra.Command, args []string) {
		delete()
	},
}

func delete() {
	var count = 0
	file, err := os.ReadFile("expenses.json")
	if err == nil {
		json.Unmarshal(file, &expenses)
	}

	id, err := strconv.Atoi(id) //converts id to string
	var updatedList []Expense
	if err == nil {
		for _, expense := range expenses {
			if expense.ID != id { //if its not the expense to delete
				updatedList = append(updatedList, Expense{ //add it to the new array
					ID:          count, //set its id to count(properly matches with index)
					DESCRIPTION: expense.DESCRIPTION,
					DATE:        expense.DATE,
					AMOUNT:      expense.AMOUNT,
				})

				count++ //increase count for the next expense
			}
		}
		updated, err := json.MarshalIndent(updatedList, "", " ")
		if err == nil {
			os.WriteFile("expenses.json", updated, 0644)
			fmt.Printf("Task %d deleted", id)
		}
	}
}

var id string

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().StringVarP(&id, "id", "i", "", "id to delete")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// deleteCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// deleteCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
