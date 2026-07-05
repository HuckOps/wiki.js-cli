/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	JsonOutput bool
	EnvFile    string
	Locale     string
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "wiki.js-cli",
	Short: "CLI tool for Wiki.js",
	Long:  "A command-line interface for managing Wiki.js content via GraphQL API",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&JsonOutput, "json", false, "Output JSON")
	rootCmd.PersistentFlags().StringVar(&EnvFile, "env", "", "Env file")
	rootCmd.PersistentFlags().StringVar(&Locale, "locale", "zh", "Locale")
}
