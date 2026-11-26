package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func updateNextID() {
	if len(tasks) == 0 {
		nextID = 1
	} else {
		maxID := tasks[0].ID
		for i := 0; i < len(tasks); i++ {
			if tasks[i].ID > maxID {
				maxID = tasks[i].ID
			}
		}
		nextID = maxID + 1
	}

}

func saveTask() {
	data, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil {
		fmt.Println(err)
		return
	}

	err = os.WriteFile("tasks.json", data, 0644)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func loadTasks() {
	data, err := os.ReadFile("tasks.json")
	if err != nil {
		tasks = []Task{} // initialize the already declared slice of type Task
		return
	}

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Println("error loading data")
		return
	}
}
