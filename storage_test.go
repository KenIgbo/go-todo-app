package main

import (
	"os"
	"reflect"
	"testing"
)

func TestUpdateNextID(t *testing.T) {
	tests := []struct {
		name     string
		initial  []Task
		expected int
	}{
		{
			name:     "empty tasks slice sets nextID to 1",
			initial:  []Task{},
			expected: 1,
		},
		{
			name: "sequential IDs sets nextID to max + 1",
			initial: []Task{
				{ID: 1, Title: "Task 1"},
				{ID: 2, Title: "Task 2"},
			},
			expected: 3,
		},
		{
			name: "non-sequential IDs finds highest ID",
			initial: []Task{
				{ID: 5, Title: "Task 5"},
				{ID: 2, Title: "Task 2"},
				{ID: 9, Title: "Task 9"},
			},
			expected: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks = tt.initial
			nextID = 0

			updateNextID()

			if nextID != tt.expected {
				t.Errorf("got nextID = %d, want %d", nextID, tt.expected)
			}
		})
	}
}

func TestSaveAndLoadTasks(t *testing.T) {
	// Switch to a temporary directory so tasks.json is isolated
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	t.Run("loadTasks when file does not exist initializes empty slice", func(t *testing.T) {
		tasks = nil
		loadTasks()

		if tasks == nil || len(tasks) != 0 {
			t.Errorf("expected empty initialized slice, got %v", tasks)
		}
	})

	t.Run("saveTask and loadTasks round-trip", func(t *testing.T) {
		expected := []Task{
			{ID: 1, Title: "Buy milk", Completed: false},
			{ID: 2, Title: "Write tests", Completed: true},
		}
		tasks = expected

		saveTask()

		// Clear global state and reload from disk
		tasks = nil
		loadTasks()

		if !reflect.DeepEqual(tasks, expected) {
			t.Errorf("loaded tasks = %+v, want %+v", tasks, expected)
		}
	})

	t.Run("loadTasks handles corrupted JSON gracefully", func(t *testing.T) {
		if err := os.WriteFile("tasks.json", []byte("{invalid json"), 0644); err != nil {
			t.Fatal(err)
		}

		tasks = []Task{{ID: 1, Title: "Existing"}}
		loadTasks() // Should print error and return without panicking
	})
}
