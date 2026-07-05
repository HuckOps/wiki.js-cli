/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	wikijs "github.com/HuckOps/wiki.js-cli/internal/wiki.js"
	"github.com/joho/godotenv"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var searchKeyword string
var searchLimit int

// searchCmd represents the search command
var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search pages by keyword",
	Long:  "Search pages in Wiki.js by keyword and display results",
	Run: func(cmd *cobra.Command, args []string) {
		if EnvFile != "" {
			if err := godotenv.Load(EnvFile); err != nil {
				log.Fatalf("Failed to load env file: %v", err)
			}
		}

		if searchKeyword == "" {
			log.Fatal("keyword is required (--keyword)")
		}

		client := wikijs.NewWikijsClient()
		result, err := client.SearchPages(searchKeyword)
		if err != nil {
			log.Fatalf("Search failed: %v", err)
		}

		if JsonOutput {
			jsonStr, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				log.Fatalf("Marshal result to JSON failed: %v", err)
			}
			fmt.Println(string(jsonStr))
			return
		}

		if result == nil || len(result.Results) == 0 {
			fmt.Println("No results found.")
			return
		}

		fmt.Printf("Total hits: %d\n\n", result.TotalHits)

		table := tablewriter.NewWriter(os.Stdout)
		table.Header([]string{"ID", "Path", "Title", "Description", "Locale"})
		for _, page := range result.Results {
			table.Append([]string{
				fmt.Sprintf("%v", page.ID),
				page.Path,
				page.Title,
				page.Description,
				page.Locale,
			})
		}
		table.Render()
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().StringVarP(&searchKeyword, "keyword", "k", "", "Search keyword (required)")
	searchCmd.MarkFlagRequired("keyword")
}
