# Go ToDo CLI Application

A simple command-line ToDo application written in Go that allows users to create, manage, and persist tasks using JSON file storage.

## Features
```
Add new tasks

View all tasks

Mark tasks as completed

Delete tasks

Edit existing tasks

Input validation for user entries

Automatically saves tasks to disk

Automatically loads saved tasks when the program starts

Unique task IDs for each task
```

## Project Structure
```
go-todo-app/
├── go.mod
├── main.go
├── task.go
├── storage.go
├── menu.go
├── tasks.json
├── task_test.go
├── storage_test.go
├── menu_test.go
└── README.md
```

## File Descriptions
**go.mod**
```
Defines the module name of the project.

Tracks project's dependencies.

Allows commands such as:
    go run .
    go build
    go test
```
**main.go**
```
Entry point of the application.

Loads tasks and initializes the program.

Handles user interaction.
```
**task.go**
```
Contains the Task struct.

Contains task-related operations such as adding, viewing, editing, completing, and deleting tasks.
```
**storage.go**
```
Handles saving and loading tasks from tasks.json.

Maintains the next available task ID.
```
**menu.go**
```
Displays the menu.
```
**task_test.go**
```
Contains automated tests for functions in task.go.
```
**storage_test.go**
```
Contains automated tests for functions in storage.go.
```
**menu_test.go**
```
Contains automated tests for functions in menu.go.
```
**tasks.json**
```
Contains previously added tasks and loads them when the program starts.
```

## Task Structure
Each task contains:
```
An ID

A title

A completion status
```
Example:
```
{ 
    "ID": 1,
    "Title": "Learn Go",
    "Completed": false
}
```

## How to Run
Ensure Go is installed on your system.

From the project folder, run the application using:

```bash
go run .
```

## Tests
From the project folder, run the tests using:

```bash
go test -v
```

## Example Menu
```
1. Add Task
2. View Tasks
3. Complete Task
4. Edit Task
5. Delete Task
6. Exit
```

## Example Usage
**Adding a Task**

Enter task title:
```
Learn Go
```

Output:
```
Task added successfully
```

**Completing a Task**

Enter task ID:
```
1
```

Output:

```
Task completed
```
**Viewing Tasks**
```
1. Learn Go [✔]

2. Build ToDo App [x]
```

## Data Persistence
Tasks are stored in a file named tasks.json.

The application automatically:
```
Loads tasks when it starts.

Saves tasks whenever changes are made.
```
This ensures that tasks are preserved even after the program exits.

## Technologies Used
```
Go

JSON

Standard Library packages:
    fmt
    os
    encoding/json
    bufio
    strings
```

## Learning Objectives
This project demonstrates:
```
Structs

Slices

Functions

File handling

JSON encoding and decoding

Input validation

Error handling

Program organization across multiple files

Basic software design principles
```