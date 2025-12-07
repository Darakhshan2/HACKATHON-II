package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/models"
	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/store"
)

var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new task to your to-do list",
	Long:  `Add a new task to your to-do list with the specified description.`,
	Args:  cobra.MinimumNArgs(1),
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

		description := strings.Join(args, " ")
		if description == "" {
			fmt.Println("Error: Task description cannot be empty.")
			os.Exit(1)
		}

		newTask := models.Task{
			ID:          s.GetNextID(tasks),
			Description: description,
			Status:      "pending",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		tasks = append(tasks, newTask)

		err = s.SaveTasks(tasks)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error saving tasks: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✅ Great! I've added \"%s\" to your list.\n", description)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
