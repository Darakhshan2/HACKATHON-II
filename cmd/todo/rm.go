package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Darakhshan2/HACKATHON-II/todo-cli-app/internal/store"
)

var rmCmd = &cobra.Command{
	Use:     "rm [task_id]",
	Aliases: []string{"remove", "delete"},
	Short:   "Remove a task from your to-do list",
	Long:    `Remove a task from your to-do list permanently using its ID, after confirmation.`,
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

		var taskToDeleteIndex = -1
		var taskDescription string
		for i, task := range tasks {
			if task.ID == taskID {
				taskToDeleteIndex = i
				taskDescription = task.Description
				break
			}
		}

		if taskToDeleteIndex == -1 {
			fmt.Fprintf(os.Stderr, "Oops! I couldn't find a task with the ID %d.\n", taskID)
			os.Exit(1)
		}

		// Prompt for confirmation
		fmt.Printf("Are you sure you want to delete \"%s\"? (y/N) ", taskDescription)
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.ToLower(strings.TrimSpace(input))

		if input != "y" && input != "yes" {
			fmt.Println("Deletion cancelled.")
			os.Exit(0)
		}

		// Perform deletion
		tasks = append(tasks[:taskToDeleteIndex], tasks[taskToDeleteIndex+1:]...)

		err = s.SaveTasks(tasks)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error saving tasks: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("✅ Okay, I've removed that task from your list.")
	},
}

func init() {
	rootCmd.AddCommand(rmCmd)
}
