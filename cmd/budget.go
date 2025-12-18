/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// budgetCmd represents the budget command
var budgetCmd = &cobra.Command{
	Use:   "budget",
	Short: "used to add or update a budget for a specific month",
	Long: `used to add or update a budget for a specific month requires two flags:
	--month=monthNumber and
	--amount=amountToSet e.g et budget --month=august --amount=200 (sets the budget for august to 200)
	`,
	Run: func(cmd *cobra.Command, args []string) {
		addBudget()
		//fmt.Println("budget called")
	},
}

// var budgets []Budget
var budgets map[string]string = make(map[string]string)

//var isIn bool

func addBudget() {
	//budgets := map[string]string{}
	file, err := os.ReadFile("budgets.json") //gets budgets.json
	month = strings.ToLower(month)           //converts month user enters to lowercase
	if err == nil {
		json.Unmarshal(file, &budgets) //saves to budgets
		/*for _, budget:= range budgets{
			if(budget.MONTH == month){
				isIn=true
				break
			}
		}*/

	} else {
		fmt.Println("budgets.json missing, creating file...")
	}

	if month != "" {
		budgets[month] = amount //sets budget using month as key
	} else {
		fmt.Println("Invalid month")
		return
	}

	updated, _ := json.MarshalIndent(budgets, "", " ") //properly formats budgets
	os.WriteFile("budgets.json", updated, 0644)        //saves to budgets.json
	fmt.Printf("Budget for %s set to %s", month, amount)
}

func init() {
	rootCmd.AddCommand(budgetCmd)
	budgetCmd.Flags().StringVarP(&month, "month", "m", "", "Month to set budget for")
	budgetCmd.Flags().StringVarP(&amount, "amount", "a", "0", "Budget to set")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// budgetCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// budgetCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
