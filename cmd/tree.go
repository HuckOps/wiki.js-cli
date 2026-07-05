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

var (
	ParentID int64
)

// treeCmd represents the tree command
var treeCmd = &cobra.Command{
	Use:   "tree",
	Short: "Display page tree structure",
	Long:  "Display the hierarchical tree structure of pages from Wiki.js",
	Run: func(cmd *cobra.Command, args []string) {
		if EnvFile != "" {
			if err := godotenv.Load(EnvFile); err != nil {
				log.Fatalf("Failed to load env file: %v", err)
			}
		}
		client := wikijs.NewWikijsClient()
		tree, err := client.GetTree(ParentID)
		if err != nil {
			log.Fatalf("Failed to get tree: %v", err)
		}
		if JsonOutput {
			jsonStr, err := json.MarshalIndent(tree, "", "  ")
			if err != nil {
				log.Fatalf("Marshal pages to JSON failed: %v", err)
			}
			fmt.Println(string(jsonStr))
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.Header([]string{"ID", "Path", "Title", "Locale", "isFolder"})
		for _, page := range tree {
			table.Append([]string{fmt.Sprintf("%d", page.ID), page.Path, page.Title, page.Locale, fmt.Sprintf("%v", page.IsFolder)})
		}
		table.Render()
	},
}

func init() {
	rootCmd.AddCommand(treeCmd)
	treeCmd.Flags().Int64Var(&ParentID, "p", 0, "Parent ID")
}
