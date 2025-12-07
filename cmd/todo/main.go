package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple CLI to manage your to-do list",
	Long: `A fast and flexible command-line tool for managing your daily tasks.
Built with Go and Cobra.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Default behavior if no subcommand is provided
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Whoops. There was an error while executing your CLI application!")
		os.Exit(1)
	}
}

func main() {
	Execute()
}

// init function to add child commands to the root command.
func init() {
	// Placeholder for adding addCmd
	// rootCmd.AddCommand(addCmd)
	// Placeholder for adding listCmd
	// rootCmd.AddCommand(listCmd)
}