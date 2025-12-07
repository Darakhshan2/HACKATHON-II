# Todo List CLI Application

This is a simple command-line interface (CLI) application for managing your to-do list. It's built with Go and designed for speed and simplicity.

## Features

*   **Add Tasks**: Quickly add new tasks to your list.
*   **List Tasks**: View all your tasks with their status.
*   **Mark as Complete**: Mark tasks as done.
*   **Edit Tasks**: Change the description of existing tasks.
*   **Remove Tasks**: Delete tasks permanently with a confirmation.

## Installation

The `todo` CLI is distributed as a single, standalone executable for various operating systems. No external runtime (like Python or Java) is required.

### Download

1.  Visit the [GitHub Releases page](https://github.com/Darakhshan2/HACKATHON-II/releases) (link will be updated after first release).
2.  Download the appropriate executable for your operating system (e.g., `todo-windows-amd64.exe`, `todo-linux-amd64`, `todo-darwin-amd64`).

### Setup (Windows)

1.  Create a folder for the `todo` application, for example, `C:\Program Files\todo-cli`.
2.  Place the downloaded `todo-windows-amd64.exe` file into this folder.
3.  Rename the executable to `todo.exe`.
4.  Add `C:\Program Files\todo-cli` to your system's `PATH` environment variable. This allows you to run `todo` commands from any directory in your terminal.

### Setup (macOS/Linux)

1.  Create a directory for the `todo` application, for example, `/usr/local/bin` (ensure this directory is in your `PATH`).
2.  Place the downloaded executable (e.g., `todo-linux-amd64`) into this directory.
3.  Rename the executable to `todo`.
4.  Make the executable runnable: `chmod +x /usr/local/bin/todo`

## Usage

Once installed, you can use the `todo` command from your terminal.

### Add a Task

To add a new task, use the `add` command:

```sh
todo add "Buy groceries"
todo add "Finish project report"
```

### List All Tasks

To see your current tasks:

```sh
todo list
```

### Mark a Task as Complete

To mark a task as done, use its ID:

```sh
todo done 1
```

### Edit a Task Description

To change the text of a task:

```sh
todo edit 1 "Buy organic groceries (and milk)"
```

### Delete a Task

To remove a task:

```sh
todo rm 2
```
You will be prompted for confirmation before deletion.

## Getting Help

For more detailed information on any command, you can use the `--help` flag:

```sh
todo --help
todo add --help
```
