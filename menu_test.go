package main

import (
	"strings"
	"testing"
)

func TestMenu(t *testing.T) {
	out := captureOutput(t, Menu)

	expectedItems := []string{
		"1. Add Task",
		"2. View Tasks",
		"3. Complete Task",
		"4. Rename Task",
		"5. Delete Task",
		"6. Exit",
	}

	for _, item := range expectedItems {
		if !strings.Contains(out, item) {
			t.Errorf("Menu output missing %q\nGot:\n%s", item, out)
		}
	}
}
