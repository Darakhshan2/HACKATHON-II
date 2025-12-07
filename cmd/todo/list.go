package main

import (
	"fmt"
	"os"
	"sort"

	"github.com/spf13/cobra"

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/store"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all your to-do tasks",
	Long:    `List all your to-do tasks, showing their ID, description, and status.`,
	Run: func(cmd *cobra.Command, args []string) {
		s, err := store.NewStore()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error initializing store: %v\n", err)
			os.Exit(1)
		}

		tasks, err := s.LoadTasks()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading tasks: %v\n", err)
			os.Exit(1)
		}

		if len(tasks) == 0 {
			fmt.Println("Your to-do list is empty. Great job, or time to add a new task!")
			return
		}

		// Sort tasks by ID for consistent output
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].ID < tasks[j].ID
		})

		fmt.Println("Here's your to-do list:")
		for _, task := range tasks {
			fmt.Printf("[%d] %s (%s)\n", task.ID, task.Description, task.Status)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
