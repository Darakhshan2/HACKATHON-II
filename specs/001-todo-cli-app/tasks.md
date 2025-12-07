# Tasks for Feature: Todo List CLI

**Branch**: `001-todo-cli-app`
**Date**: 2025-12-06
**Spec**: [./spec.md](./spec.md)
**Plan**: [./plan.md](./plan.md)

## Implementation Strategy

The implementation will follow an iterative, Test-Driven Development (TDD) approach, focusing on delivering core user stories in prioritized increments. We will start with foundational setup, then proceed through user stories in priority order (P1, P2, P3). Each user story phase will include writing tests before implementation to ensure correctness and prevent regressions.

The Most Viable Product (MVP) for this feature will include User Story 1 (Add and View Tasks), providing fundamental functionality for users to begin managing their tasks.

## Task Breakdown

### Phase 1: Setup

*(Initialize the project structure and basic dependencies)*

- [X] T001 Create Go module `github.com/Darakhshan2/HACKATHON-II/todo-cli-app` in the repository root.
- [X] T002 Create base project structure: `cmd/todo`, `internal/store`, `internal/models`.
- [X] T003 Install `Cobra` CLI framework: `go get github.com/spf13/cobra@latest`
- [X] T004 Create `cmd/todo/main.go` for the main CLI entry point.
- [X] T005 Initialize root Cobra command in `cmd/todo/main.go`.

### Phase 2: Foundational Components

*(Implement core data structures and storage mechanisms, prerequisite for all user stories)*

- [X] T006 Define `Task` struct in `internal/models/task.go` based on `data-model.md`.
- [X] T007 Implement JSON file storage interface (LoadTasks, SaveTasks) in `internal/store/store.go`.
- [X] T008 Implement ID generation logic for new tasks.

### Phase 3: User Story 1 (P1: Add & View Tasks)

*(Goal: User can successfully add new tasks and view all existing tasks)*

- **Independent Test Criteria**: The user can run a command to add a task, and then run a command to view tasks and see the newly added task in the list. This delivers the core value of capturing tasks.

- [X] T009 [P] [US1] Create `cmd/todo/add.go` for the `add` command.
- [X] T010 [P] [US1] Create `cmd/todo/list.go` for the `list` command.
- [X] T011 [US1] Write unit tests for `add` command logic in `cmd/todo/add_test.go`.
- [X] T012 [US1] Implement `todo add` logic in `cmd/todo/add.go` (parse description, create task, save).
- [X] T013 [US1] Write unit tests for `list` command logic in `cmd/todo/list_test.go`.
- [X] T014 [US1] Implement `todo list` logic in `cmd/todo/list.go` (load tasks, display formatted list with status).
- [X] T015 [US1] Write integration test for `todo add` and `todo list` commands in `tests/integration/add_list_test.go`.

### Phase 4: User Story 2 (P2: Update Task Status)

*(Goal: User can mark a task as complete)*

- **Independent Test Criteria**: The user can add a task, then run a command to mark it as complete. Viewing the list again should show the updated status.

- [X] T016 [P] [US2] Create `cmd/todo/done.go` for the `done` command.
- [X] T017 [US2] Write unit tests for `done` command logic in `cmd/todo/done_test.go`.
- [X] T018 [US2] Implement `todo done` logic in `cmd/todo/done.go` (parse ID, update status, save).
- [X] T019 [US2] Write integration test for `todo done` command in `tests/integration/done_test.go`.

### Phase 5: User Story 3 (P3: Edit Task Description)

*(Goal: User can change the text of an existing task)*

- **Independent Test Criteria**: The user can add a task, then run a command to edit its description. Viewing the list again should show the modified text.

- [X] T020 [P] [US3] Create `cmd/todo/edit.go` for the `edit` command.
- [X] T021 [US3] Write unit tests for `edit` command logic in `cmd/todo/edit_test.go`.
- [X] T022 [US3] Implement `todo edit` logic in `cmd/todo/edit.go` (parse ID and new description, update, save).
- [X] T023 [US3] Write integration test for `todo edit` command in `tests/integration/edit_test.go`.

### Phase 6: User Story 4 (P3: Delete Task)

*(Goal: User can permanently remove a task)*

- **Independent Test Criteria**: The user can add a task, then run a command to delete it (with confirmation). Listing tasks again should show that the task is gone.

- [X] T024 [P] [US4] Create `cmd/todo/rm.go` for the `rm` command.
- [X] T025 [US4] Write unit tests for `rm` command logic in `cmd/todo/rm_test.go`.
- [X] T026 [US4] Implement `todo rm` logic in `cmd/todo/rm.go` (parse ID, prompt for confirmation, delete, save).
- [X] T027 [US4] Write integration test for `todo rm` command in `tests/integration/rm_test.go`.

### Final Phase: Polish & Cross-Cutting Concerns

*(Refinement, build processes, and overarching improvements)*

- [X] T028 Implement user-friendly error messages for non-existent tasks (FR-009).
- [X] T029 Implement user-friendly output and tone for all commands (FR-008).
- [X] T030 Implement build scripts/Makefile for cross-platform executables.
- [X] T031 Update `README.md` with installation and usage instructions based on `quickstart.md`.

## Task Dependencies

- Phase 1 tasks must be completed before Phase 2 tasks.
- Phase 2 tasks must be completed before any user story phase tasks.
- User stories can generally be implemented independently once foundational tasks are complete, but should follow priority order (P1 -> P2 -> P3).
- Within each user story phase, tests are written before implementation.

## Parallel Execution Opportunities

- Within User Story 1, tasks T009 and T010 can be developed in parallel as they create distinct files for different commands.
- T011 and T013 (unit tests for add/list) can be developed in parallel.
- Integration tests (T015, T019, T023, T027) can be developed in parallel once their respective command logic is in place.
- All "Create" tasks (T009, T010, T016, T020, T024) for command files are independent and can be parallelized.

## MVP Scope

The suggested Most Viable Product (MVP) for this feature includes the completion of **Phase 1: Setup**, **Phase 2: Foundational Components**, and **Phase 3: User Story 1 (Add & View Tasks)**. This delivers the core functionality for users to begin tracking tasks.
