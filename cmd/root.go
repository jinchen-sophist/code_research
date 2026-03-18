package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "code_research",
	Short: "LLM research CLI",
	Long:  "A CLI tool for interacting with LLM models via eino framework.",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(askCmd)
}
