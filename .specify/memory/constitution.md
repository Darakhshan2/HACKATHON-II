<!--
---
Sync Impact Report
---
- Version change: 0.0.0 -> 1.0.0
- New Principles:
  - I. Simplicity and Speed
  - II. Plain Text First
  - III. Core Functionality over Features
  - IV. Zero Dependencies
  - V. Test-Driven Development
- Sections Added:
  - Development Workflow
  - Quality Gates
- Templates Checked:
  - ✅ .specify/templates/plan-template.md
  - ✅ .specify/templates/spec-template.md
  - ✅ .specify/templates/tasks-template.md
- Follow-up TODOs: None
-->
# CLI Todo-List Maker Constitution

## Core Principles

### I. Simplicity and Speed
The CLI must be intuitive and fast. Commands should be simple, memorable, and require minimal keystrokes. The core user experience is adding and viewing tasks instantly.

### II. Plain Text First
Data should be stored in a human-readable, plain text format (like Markdown or JSON). This ensures data portability, version control friendliness, and accessibility with any text editor.

### III. Core Functionality over Features
Prioritize the reliability and performance of core todo list functions: add, list, complete, and delete. New features must not compromise the core experience.

### IV. Zero Dependencies
The final executable should be self-contained and require no external dependencies or runtime environments to be installed by the user.

### V. Test-Driven Development
Every feature or bug fix must be accompanied by automated tests to ensure correctness and prevent regressions. TDD is mandatory: Tests are written, user-approved, and failing before implementation begins. The Red-Green-Refactor cycle is strictly enforced.

## Development Workflow

All changes will be introduced through Pull Requests (PRs). Each PR must be reviewed and approved by at least one other contributor before being merged. The PR description should clearly explain the "what" and "why" of the change.

## Quality Gates

Automated checks must pass for every PR. This includes linting, type-checking, and running the full test suite. No PR will be merged if any of these checks fail.

## Governance

This Constitution supersedes all other practices and conventions. Amendments require a formal proposal, review, and approval process, documented in a new PR. All code reviews must validate compliance with these principles.

**Version**: 1.0.0 | **Ratified**: 2025-12-06 | **Last Amended**: 2025-12-06