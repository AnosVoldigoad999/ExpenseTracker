/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// exportcsvCmd represents the exportcsv command
var exportcsvCmd = &cobra.Command{
	Use:   "exportcsv",
	Short: "exports expenses to csv file in current directory",
	Long:  `exports expenses to csv file in current directory (e.g et exportcsv)`,
	Run: func(cmd *cobra.Command, args []string) {
		exportToCsv()
		//fmt.Println("exportcsv called")
	},
}

func exportToCsv() error {
	file, err := os.ReadFile("expenses.json") //gets expenses.json
	if err == nil {
		json.Unmarshal(file, &expenses)         //saves to expenses
		csvfile, _ := os.Create("expenses.csv") //creates expenses.csv
		writer := csv.NewWriter(csvfile)        //prepares the file to accept CSV rows
		defer writer.Flush()                    //forces buffered data to be written to disk

		writer.Write([]string{"ID", "Date", "Description", "Amount", "Category"}) //writes first row(header)

		for _, expense := range expenses {
			writer.Write([]string{ //writes all other rows
				fmt.Sprintf("%d", expense.ID),
				expense.DATE,
				expense.DESCRIPTION,
				expense.AMOUNT,
				expense.CATEGORY,
			})
		}
		fmt.Println("Expenses exported to csv file in this directory")
		return writer.Error()
	} else {
		fmt.Println("error occured while trying read the file:")
		return err
	}
}

func init() {
	rootCmd.AddCommand(exportcsvCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// exportcsvCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// exportcsvCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
