# Data Model for Todo List CLI

This document defines the data structures for the `001-todo-cli-app` feature, based on the `Key Entities` section of the feature specification.

## Task Entity

Represents a single to-do item in the list.

### Fields

| Field | Type | Description | Validation Rules |
|---|---|---|---|
| `id` | `integer` | A unique numerical identifier for the task. Automatically assigned. | Must be unique and greater than 0. |
| `description` | `string` | The text content of the to-do item. | Required, cannot be empty. Max length of 255 characters. |
| `status` | `string` | The current state of the task. | Must be one of: 'pending', 'completed'. Defaults to 'pending'. |
| `created_at` | `timestamp` | The date and time when the task was created. | Automatically set upon creation. |
| `updated_at` | `timestamp` | The date and time when the task was last modified. | Automatically updated on any change. |

### State Transitions

A `Task` can transition between the following states:

- **(creation)** -> `pending`
- `pending` -> `completed`

A task cannot be transitioned from `completed` back to `pending` in the current design.

### Example JSON Representation

```json
{
  "id": 1,
  "description": "Buy milk",
  "status": "pending",
  "created_at": "2025-12-06T20:00:00Z",
  "updated_at": "2025-12-06T20:00:00Z"
}
```

```json
{
  "id": 2,
  "description": "Walk the dog",
  "status": "completed",
  "created_at": "2025-12-06T19:30:00Z",
  "updated_at": "2025-12-06T20:05:00Z"
}
```
