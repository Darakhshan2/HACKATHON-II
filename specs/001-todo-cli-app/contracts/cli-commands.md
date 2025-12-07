# CLI Contracts for Todo List CLI

This document defines the command-line interface for the `todo` application. These commands and their arguments serve as the public contract for the tool.

The base command is `todo`.

## Commands

### `todo add <description>`

Adds a new task to the to-do list.

- **Arguments**:
  - `description` (string, required): The text of the task to add. Must be enclosed in quotes if it contains spaces.
- **Example**:
  ```sh
  todo add "Buy groceries"
  ```
- **Output on Success**:
  ```
  ✅ Great! I've added "Buy groceries" to your list.
  ```

---

### `todo list`

Lists all tasks.

- **Alias**: `ls`
- **Arguments**: None.
- **Example**:
  ```sh
  todo list
  ```
- **Output on Success (with tasks)**:
  ```
  Here's your to-do list:
  [1] Buy groceries (pending)
  [2] Walk the dog (completed)
  [3] Read a book (pending)
  ```
- **Output on Success (no tasks)**:
  ```
  Your to-do list is empty. Great job, or time to add a new task!
  ```

---

### `todo done <task_id>`

Marks a task as complete.

- **Alias**: `complete`
- **Arguments**:
  - `task_id` (integer, required): The ID number of the task to mark as complete.
- **Example**:
  ```sh
  todo done 1
  ```
- **Output on Success**:
  ```
  ✅ Excellent! I've marked task 1 as complete. Keep it up!
  ```
- **Output on Error (not found)**:
  ```
  Oops! I couldn't find a task with the ID 1.
  ```

---

### `todo edit <task_id> <new_description>`

Edits the description of an existing task.

- **Arguments**:
  - `task_id` (integer, required): The ID number of the task to edit.
  - `new_description` (string, required): The new text for the task. Must be enclosed in quotes if it contains spaces.
- **Example**:
  ```sh
  todo edit 1 "Buy organic groceries"
  ```
- **Output on Success**:
  ```
  ✅ Got it. Task 1 has been updated.
  ```
- **Output on Error (not found)**:
  ```
  Oops! I couldn't find a task with the ID 1.
  ```

---

### `todo rm <task_id>`

Removes a task from the list permanently.

- **Alias**: `remove`, `delete`
- **Arguments**:
  - `task_id` (integer, required): The ID number of the task to remove.
- **Interaction**: Will prompt the user for confirmation before deleting.
  ```sh
  todo rm 1
  Are you sure you want to delete "Buy organic groceries"? (y/N) y
  ```
- **Output on Success**:
  ```
  ✅ Okay, I've removed that task from your list.
  ```
- **Output on Error (not found)**:
  ```
  Oops! I couldn't find a task with the ID 1.
  ```
