/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"log"

	wikijs "github.com/HuckOps/wiki.js-cli/internal/wiki.js"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var PageID int64
var PagePath string

// pageCmd represents the page command
var pageCmd = &cobra.Command{
	Use:   "page",
	Short: "Fetch a single page by ID or path",
	Long:  "Fetch and display a single page from Wiki.js by ID or path",
	Run: func(cmd *cobra.Command, args []string) {
		if EnvFile != "" {
			if err := godotenv.Load(EnvFile); err != nil {
				log.Fatalf("Failed to load env file: %v", err)
			}
		}
		client := wikijs.NewWikijsClient()
		var page *wikijs.PageDetail
		var err error

		if PagePath != "" {
			page, err = client.FetchPageByPath(PagePath, Locale)
		} else {
			page, err = client.FetchPage(PageID)
		}
		if err != nil {
			log.Fatalf("Failed to fetch page: %v", err)
		}
		if JsonOutput {
			jsonStr, err := json.MarshalIndent(page, "", "  ")
			if err != nil {
				log.Fatalf("Marshal pages to JSON failed: %v", err)
			}
			fmt.Println(string(jsonStr))
			return
		}

		fmt.Printf("ID: %d\n", page.ID)
		fmt.Printf("Path: %s\n", page.Path)
		fmt.Printf("Hash: %s\n", page.Hash)
		fmt.Printf("Title: %s\n", page.Title)
		fmt.Printf("Description: %s\n", page.Description)
		fmt.Printf("Tags: %v\n", page.Tags)
		fmt.Printf("Locale: %s\n", page.Locale)
		fmt.Printf("Author: %s(%s)\n", page.AuthorName, page.AuthorEmail)
		fmt.Printf("Creator: %s(%s)\n", page.CreatorName, page.CreatorEmail)

		fmt.Printf("Created: %s\n", page.CreatedAt)
		fmt.Printf("Updated: %s\n", page.UpdatedAt)

		fmt.Println("********************************************************************")
		fmt.Printf("Content: \n%s\n", page.Content)
		fmt.Println("********************************************************************")
		fmt.Printf("Rendered: \n%s\n", page.Render)
	},
}

func init() {
	rootCmd.AddCommand(pageCmd)
	pageCmd.Flags().Int64Var(&PageID, "id", 0, "Page ID")
	pageCmd.Flags().StringVar(&PagePath, "path", "", "Page Path")
}
