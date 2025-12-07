# Research & Decisions for Todo List CLI

This document records the key technical decisions made during the planning phase for the `001-todo-cli-app` feature.

## 1. Programming Language Selection

- **Decision**: Use Go as the programming language for the CLI application.
- **Rationale**: The project constitution has a strict "Zero Dependencies" principle. Go is a compiled language that produces a single, native, dependency-free executable for multiple platforms. It is also highly performant and has a strong standard library and ecosystem for building CLI tools, making it an ideal choice.
- **Alternatives Considered**:
  - **Python with PyInstaller**: Rejected due to the user's preference for a natively compiled solution and to better adhere to the "Zero Dependencies" principle without external packaging tools.
  - **Rust**: While it also produces a single binary, it has a steeper learning curve and is more complex than Go, making it overkill for a simple CLI tool where performance is not a critical bottleneck.
  - **PowerShell**: Rejected by the user.

## 2. CLI Framework

- **Decision**: Use the `Cobra` library for the CLI framework.
- **Rationale**: `Cobra` is a very popular and well-supported library in the Go ecosystem for building modern CLI applications. It provides a simple structure for creating commands, sub-commands, and flags, which will make the CLI easy to use and maintain.
- **Alternatives Considered**:
  - **Go Standard Library (`flag`)**: Viable for very simple CLIs, but `Cobra` provides a much better structure for applications with multiple commands and will result in a more user-friendly experience.
  - **`urfave/cli`**: Another popular alternative to `Cobra`, but `Cobra` is generally considered more powerful and is used by many large Go projects (like Docker and Kubernetes).

## 3. Data Storage

- **Decision**: Use a local JSON file for data storage.
- **Rationale**: This aligns with the "Plain Text First" principle in the constitution. A JSON file is human-readable, easy to parse in Go, and sufficient for the scale of a single-user local application. It requires no external database drivers or dependencies.
- **Alternatives Considered**:
  - **SQLite**: A more robust database solution, but it adds complexity and is not as easily human-readable as a JSON file. It would be overkill for this project.
  - **Plain text file (e.g., CSV or custom format)**: More difficult to parse and update reliably compared to JSON, especially when task descriptions might contain special characters.