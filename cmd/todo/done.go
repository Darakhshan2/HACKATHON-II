package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/store"
)

var doneCmd = &cobra.Command{
	Use:     "done [task_id]",
	Aliases: []string{"complete"},
	Short:   "Mark a task as complete",
	Long:    `Mark a task as complete using its ID.`,
	Args:    cobra.ExactArgs(1),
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

		found := false
		for i := range tasks {
			if tasks[i].ID == taskID {
				tasks[i].Status = "completed"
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

		fmt.Printf("✅ Excellent! I've marked task %d as complete. Keep it up!\n", taskID)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
