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

// summaryCmd represents the summary command
var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "gives a total of all expenses for a month specified or all time",
	Long: `gives a total of all expenses for a month specified or all time , takes one flag:
	--month=month e.g et summary --month=8(summary for august)`,
	Run: func(cmd *cobra.Command, args []string) {
		summarize()
	},
}

var month string

func summarize() {
	var total = 0
	file, err := os.ReadFile("expenses.json")
	if err == nil {
		json.Unmarshal(file, &expenses)
		if month == "" {
			for _, expense := range expenses { //adds all expenses to total
				amount, err := strconv.Atoi(expense.AMOUNT)
				if err == nil {
					total += amount
				}
			}
			fmt.Printf("Total expenses: $%d", total)
		} else { //adds all expenses in a certain month to total
			newMonth, _ := strconv.Atoi(month)                                   //converts month passed to int
			mon, _ := time.Parse("2006-1-2", fmt.Sprintf("2006-%d-2", newMonth)) //used to get date
			for _, expense := range expenses {
				exMon, _ := time.Parse("2006-01-02", expense.DATE)
				if exMon.Month() == mon.Month() { //compares months
					amount, _ := strconv.Atoi(expense.AMOUNT)
					total += amount
				}
			}
			//fmt.Println("month=", mon.Month())
			fmt.Printf("Total expenses for %s : $%d", mon.Month(), total)
		}
	}
}

func init() {
	rootCmd.AddCommand(summaryCmd)

	summaryCmd.Flags().StringVarP(&month, "month", "m", "", "Month to summarize")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// summaryCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// summaryCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
