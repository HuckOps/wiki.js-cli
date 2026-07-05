/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"
	"os"

	wikijs "github.com/HuckOps/wiki.js-cli/internal/wiki.js"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var (
	createFilePath    string
	createTitle       string
	createPath        string
	createLocale      string
	createPublish     bool
	createIsPrivate   bool
	createDescription string
)

// createCmd represents the create command
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new page",
	Long:  "Create a new page in Wiki.js with content read from a Markdown file",
	Run: func(cmd *cobra.Command, args []string) {
		if EnvFile != "" {
			if err := godotenv.Load(EnvFile); err != nil {
				log.Fatalf("Failed to load env file: %v", err)
			}
		}

		// Read content from file
		contentBytes, err := os.ReadFile(createFilePath)
		if err != nil {
			log.Fatalf("Failed to read content file: %v", err)
		}
		content := string(contentBytes)

		client := wikijs.NewWikijsClient()
		result, err := client.CreatePage(&wikijs.CreatePage{
			Content:     content,
			Description: createDescription,
			Editor:      "markdown",
			IsPrivate:   createIsPrivate,
			IsPublished: createPublish,
			Locale:      createLocale,
			Path:        createPath,
			Title:       createTitle,
			Tags:        []string{},
		})
		if err != nil {
			log.Fatalf("Create page failed: %v", err)
		}

		if !result.Succeeded {
			log.Fatalf("Create page failed: %s (code: %v)", result.Message, result.ErrorCode)
		}

		fmt.Printf("Page created successfully: %s\n", result.Slug)
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
	createCmd.Flags().StringVar(&createTitle, "title", "", "Page title (required)")
	createCmd.Flags().StringVar(&createPath, "path", "", "Page path (required)")
	createCmd.Flags().StringVar(&createLocale, "locale", "", "Page locale (required)")
	createCmd.Flags().StringVar(&createFilePath, "file", "", "Content file path (required)")
	createCmd.Flags().StringVar(&createDescription, "description", "", "Page description")
	createCmd.Flags().BoolVar(&createPublish, "publish", true, "Publish the page immediately")
	createCmd.Flags().BoolVar(&createIsPrivate, "private", false, "Make the page private")
	createCmd.MarkFlagRequired("title")
	createCmd.MarkFlagRequired("path")
	createCmd.MarkFlagRequired("locale")
	createCmd.MarkFlagRequired("file")
}
