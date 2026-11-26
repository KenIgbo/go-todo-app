package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

func addTask() {
	fmt.Print("Enter Task title: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)
	if title == "" {
		fmt.Println("Task title cannot be empty")
		return
	}

	for i := 0; i < len(tasks); i++ {
		if tasks[i].Title == title {
			fmt.Println("Task with this title already exists")
			return
		}
	}

	newTask := Task{Title: title, ID: nextID}

	tasks = append(tasks, newTask)
	saveTask()
	nextID++
	fmt.Printf("Task '%s' added successfully\n", title)
}

func viewTasks() {
	if len(tasks) == 0 {
		fmt.Println("No tasks to display")
		return
	}

	table := [][]any{{"ID", "Task", "Status"}}

	for _, task := range tasks {
		body := []any{}

		if !task.Completed {
			status = "[x]"
		} else {
			status = "[✔]"
		}

		body = append(body, task.ID, task.Title, status)

		table = append(table, body)
	}

	w := tabwriter.NewWriter(os.Stdout, 1, 1, 5, ' ', 1)
	for _, row := range table {
		for _, val := range row {
			fmt.Fprintf(w, "%v\t", val)
		}
		fmt.Fprintln(w)
	}
	w.Flush()

}

func completeTask() {
	if len(tasks) == 0 {
		fmt.Println("No tasks to complete! add task")
		return
	}

	cnt := 0
	for i := 0; i < len(tasks); i++ {
		if tasks[i].Completed {
			cnt++
		}
	}
	if cnt == len(tasks) {
		fmt.Println("All tasks completed")
		return
	}

	fmt.Print("Enter task ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println("ID must be a number")
		return
	}

	for i := 0; i < len(tasks); i++ {
		if tasks[i].ID == idInt {
			if tasks[i].Completed {
				fmt.Println("Task already completed")
				return
			}

			tasks[i].Completed = true
			saveTask()
			fmt.Println("Task marked completed")
			return
		}
	}

	fmt.Println("ID not found")
}

func renameTask() {
	if len(tasks) == 0 {
		fmt.Println("No tasks to rename")
		return
	}

	fmt.Print("Enter task ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println("ID must be a number")
		return
	}

	for i := 0; i < len(tasks); i++ {
		if tasks[i].ID == idInt {
			fmt.Print("Enter new title: ")
			newTitle, _ := reader.ReadString('\n')
			newTitle = strings.TrimSpace(newTitle)
			if newTitle == "" {
				fmt.Println("Task title cannot be empty")
				return
			}

			tasks[i].Title = newTitle
			saveTask()
			fmt.Printf("Task renamed to '%s' successfully\n", newTitle)
			return
		}
	}

	fmt.Println("ID not found")
}

func deleteTask() {
	if len(tasks) == 0 {
		fmt.Println("No tasks to delete")
		return
	}

	fmt.Print("Enter task ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println("ID must be a number")
		return
	}

	for i := 0; i < len(tasks); i++ {
		if tasks[i].ID == idInt {
			if len(tasks) == 1 {
				tasks = tasks[:0] // slice from start to zero to delete only item in slice
				saveTask()
				fmt.Println("Task deleted successfully")
				return
			}

			if i == len(tasks)-1 {
				tasks = tasks[:i]
				saveTask()
				fmt.Println("Task deleted successfully")
				return
			}

			tasks = append(tasks[:i], tasks[i+1:]...)
			saveTask()
			fmt.Println("Task deleted successfully")
			return
		}
	}

	fmt.Println("ID not found")
}
