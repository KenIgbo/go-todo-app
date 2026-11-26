package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// setupTestEnv isolates the working directory and resets global state.
func setupTestEnv(t *testing.T) func() {
	t.Helper()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	tasks = []Task{}
	nextID = 1
	origReader := reader

	return func() {
		reader = origReader
		os.Chdir(origDir)
	}
}

// mockInput sets the global reader to feed simulated user input.
func mockInput(input string) {
	reader = bufio.NewReader(strings.NewReader(input))
}

// captureOutput runs fn and returns everything written to os.Stdout.
func captureOutput(t *testing.T, fn func()) string {
	t.Helper()
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = origStdout

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestAddTask(t *testing.T) {
	cleanup := setupTestEnv(t)
	defer cleanup()

	t.Run("successfully adds a new task", func(t *testing.T) {
		mockInput("Learn Go testing\n")
		out := captureOutput(t, addTask)

		if len(tasks) != 1 {
			t.Fatalf("expected 1 task, got %d", len(tasks))
		}
		if tasks[0].Title != "Learn Go testing" || tasks[0].ID != 1 || tasks[0].Completed {
			t.Errorf("unexpected task state: %+v", tasks[0])
		}
		if nextID != 2 {
			t.Errorf("expected nextID = 2, got %d", nextID)
		}
		if !strings.Contains(out, "added successfully") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("rejects empty title", func(t *testing.T) {
		mockInput("   \n")
		out := captureOutput(t, addTask)

		if len(tasks) != 1 {
			t.Errorf("expected task count to remain 1, got %d", len(tasks))
		}
		if !strings.Contains(out, "cannot be empty") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("rejects duplicate title", func(t *testing.T) {
		mockInput("Learn Go testing\n")
		out := captureOutput(t, addTask)

		if len(tasks) != 1 {
			t.Errorf("expected task count to remain 1, got %d", len(tasks))
		}
		if !strings.Contains(out, "already exists") {
			t.Errorf("unexpected output: %q", out)
		}
	})
}

func TestViewTasks(t *testing.T) {
	cleanup := setupTestEnv(t)
	defer cleanup()

	t.Run("displays message when no tasks exist", func(t *testing.T) {
		tasks = []Task{}
		out := captureOutput(t, viewTasks)

		if !strings.Contains(out, "No tasks to display") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("displays formatted table with status icons", func(t *testing.T) {
		tasks = []Task{
			{ID: 1, Title: "Incomplete Task", Completed: false},
			{ID: 2, Title: "Done Task", Completed: true},
		}
		out := captureOutput(t, viewTasks)

		if !strings.Contains(out, "Incomplete Task") || !strings.Contains(out, "[x]") {
			t.Errorf("missing incomplete task formatting in output:\n%s", out)
		}
		if !strings.Contains(out, "Done Task") || !strings.Contains(out, "[✔]") {
			t.Errorf("missing completed task formatting in output:\n%s", out)
		}
	})
}

func TestCompleteTask(t *testing.T) {
	cleanup := setupTestEnv(t)
	defer cleanup()

	t.Run("handles empty task list", func(t *testing.T) {
		tasks = []Task{}
		out := captureOutput(t, completeTask)
		if !strings.Contains(out, "No tasks to complete") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("handles non-numeric ID", func(t *testing.T) {
		tasks = []Task{{ID: 1, Title: "Task 1", Completed: false}}
		mockInput("abc\n")
		out := captureOutput(t, completeTask)
		if !strings.Contains(out, "ID must be a number") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("handles non-existent ID", func(t *testing.T) {
		tasks = []Task{{ID: 1, Title: "Task 1", Completed: false}}
		mockInput("99\n")
		out := captureOutput(t, completeTask)
		if !strings.Contains(out, "ID not found") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("marks valid task as completed", func(t *testing.T) {
		tasks = []Task{
			{ID: 1, Title: "Task 1", Completed: true},
			{ID: 2, Title: "Task 2", Completed: false},
		}
		mockInput("2\n")
		out := captureOutput(t, completeTask)

		if !tasks[1].Completed {
			t.Errorf("expected task 2 to be completed")
		}
		if !strings.Contains(out, "Task marked completed") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("notifies if task is already completed", func(t *testing.T) {
		tasks = []Task{
			{ID: 1, Title: "Task 1", Completed: true},
			{ID: 2, Title: "Task 2", Completed: false},
		}
		mockInput("1\n")
		out := captureOutput(t, completeTask)

		if !strings.Contains(out, "Task already completed") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("notifies when all tasks are already completed", func(t *testing.T) {
		tasks = []Task{{ID: 1, Title: "Task 1", Completed: true}}
		out := captureOutput(t, completeTask)
		if !strings.Contains(out, "All tasks completed") {
			t.Errorf("unexpected output: %q", out)
		}
	})
}

func TestRenameTask(t *testing.T) {
	cleanup := setupTestEnv(t)
	defer cleanup()

	t.Run("handles empty task list", func(t *testing.T) {
		tasks = []Task{}
		out := captureOutput(t, renameTask)
		if !strings.Contains(out, "No tasks to rename") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("rejects empty new title", func(t *testing.T) {
		tasks = []Task{{ID: 1, Title: "Old Title"}}
		mockInput("1\n   \n")
		out := captureOutput(t, renameTask)

		if tasks[0].Title != "Old Title" {
			t.Errorf("expected title to remain 'Old Title', got %q", tasks[0].Title)
		}
		if !strings.Contains(out, "cannot be empty") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("successfully renames task", func(t *testing.T) {
		tasks = []Task{{ID: 1, Title: "Old Title"}}
		mockInput("1\nNew Title\n")
		out := captureOutput(t, renameTask)

		if tasks[0].Title != "New Title" {
			t.Errorf("expected title 'New Title', got %q", tasks[0].Title)
		}
		if !strings.Contains(out, "renamed to 'New Title' successfully") {
			t.Errorf("unexpected output: %q", out)
		}
	})
}

func TestDeleteTask(t *testing.T) {
	cleanup := setupTestEnv(t)
	defer cleanup()

	t.Run("deletes the only task in list", func(t *testing.T) {
		tasks = []Task{{ID: 1, Title: "Solo"}}
		mockInput("1\n")
		out := captureOutput(t, deleteTask)

		if len(tasks) != 0 {
			t.Errorf("expected 0 tasks, got %d", len(tasks))
		}
		if !strings.Contains(out, "deleted successfully") {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("deletes middle task in list", func(t *testing.T) {
		tasks = []Task{
			{ID: 1, Title: "First"},
			{ID: 2, Title: "Second"},
			{ID: 3, Title: "Third"},
		}
		mockInput("2\n")
		captureOutput(t, deleteTask)

		if len(tasks) != 2 || tasks[0].ID != 1 || tasks[1].ID != 3 {
			t.Errorf("unexpected remaining tasks: %+v", tasks)
		}
	})

	t.Run("deletes last task in list", func(t *testing.T) {
		tasks = []Task{
			{ID: 1, Title: "First"},
			{ID: 2, Title: "Second"},
			{ID: 3, Title: "Third"},
		}
		mockInput("3\n")
		captureOutput(t, deleteTask)

		if len(tasks) != 2 || tasks[0].ID != 1 || tasks[1].ID != 2 {
			t.Errorf("unexpected remaining tasks: %+v", tasks)
		}
	})
}
