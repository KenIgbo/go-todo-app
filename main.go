package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Task struct {
	Title     string
	ID        int
	Completed bool
}

var nextID int

var status string

var tasks []Task

var reader = bufio.NewReader(os.Stdin)

func main() {
	fmt.Println()

	fmt.Println(strings.Repeat("=", 20), "TODO LIST APP", strings.Repeat("=", 20))

	loadTasks()

	updateNextID()

	for {
		Menu()

		fmt.Print("Select an option: ")
		option, _ := reader.ReadString('\n')
		option = strings.TrimSpace(option)

		switch option {
		case "1":
			addTask()
		case "2":
			viewTasks()
		case "3":
			completeTask()
		case "4":
			renameTask()
		case "5":
			deleteTask()
		case "6":
			exit()
		default:
			fmt.Println("Unknown option! please select a number between 1 and 6")
		}
	}
}

func exit() {
	os.Exit(1)
}
