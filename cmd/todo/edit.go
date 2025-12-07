package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/store"
)

var editCmd = &cobra.Command{
	Use:   "edit [task_id] [new_description]",
	Short: "Edit the description of an existing task",
	Long:  `Edit the description of an existing task using its ID.`,
	Args:  cobra.MinimumNArgs(2), // Requires task ID and at least one word for description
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

		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Invalid task ID. Please provide a number.\n")
			os.Exit(1)
		}

		newDescription := strings.Join(args[1:], " ")
		if newDescription == "" {
			fmt.Fprintf(os.Stderr, "Error: New task description cannot be empty.\n")
			os.Exit(1)
		}

		found := false
		for i := range tasks {
			if tasks[i].ID == taskID {
				tasks[i].Description = newDescription
				tasks[i].UpdatedAt = time.Now()
				found = true
				break
			}
		}

		if !found {
			fmt.Fprintf(os.Stderr, "Oops! I couldn't find a task with the ID %d.\n", taskID)
			os.Exit(1)
		}

		err = s.SaveTasks(tasks)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error saving tasks: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✅ Got it. Task %d has been updated.\n", taskID)
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}
