/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	wikijs "github.com/HuckOps/wiki.js-cli/internal/wiki.js"
	"github.com/joho/godotenv"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

// pagesCmd represents the pages command
var pagesCmd = &cobra.Command{
	Use:   "pages",
	Short: "List all pages",
	Long:  "List all pages from Wiki.js",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("pages", EnvFile)
		if EnvFile != "" {
			if err := godotenv.Load(EnvFile); err != nil {
				log.Fatalf("Failed to load env file: %v", err)
			}
		}
		client := wikijs.NewWikijsClient()
		pages, err := client.GetPages()
		if err != nil {
			log.Fatalf("GetPages() failed: %v", err)
			return
		}
		if JsonOutput {
			jsonStr, err := json.MarshalIndent(pages, "", "  ")
			if err != nil {
				log.Fatalf("Marshal pages to JSON failed: %v", err)
			}
			fmt.Println(string(jsonStr))
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.Header([]string{"ID", "Path", "Title", "Description", "Locale", "Created At", "Updated At"})
		for _, page := range pages {
			table.Append([]string{
				fmt.Sprintf("%d", page.ID),
				page.Path,
				page.Title,
				page.Description,
				page.Locale,
				page.CreatedAt.Format(time.DateTime),
				page.UpdatedAt.Format(time.DateTime),
			})
		}
		table.Render()
	},
}

func init() {
	rootCmd.AddCommand(pagesCmd)
}
