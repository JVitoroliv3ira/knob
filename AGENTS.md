# Knob

## Overview

Knob is a lightweight command-line application designed to manage system audio input and output devices through an interactive terminal user interface (TUI).

The project aims to provide a simple, efficient, and intuitive way to control audio devices directly from the terminal, without relying on graphical desktop applications.

## Stack

- Go - Core application and business logic.
- Bubble Tea - Terminal user interface and state management.
- Lip Gloss - Terminal styling and layout.

## Architecture

Knob follows a lightweight, modular architecture with a clear separation of concerns between the terminal user interface and the system audio management layer.
The TUI follows The Elm Architecture (TEA), using the Model, Update, and View pattern provided by Bubble Tea.

### Components

- TUI: Responsible for rendering the interface, managing application state, and handling user interactions.
- Audio: Responsible for discovering and managing audio input and output devices and interacting with the underlying system audio backend.
- CLI: Responsible for application initialization, command-line arguments, and component configuration.

## Structure

knob/
├── cmd/
│   └── knob/
│       └── main.go
├── internal/
│   ├── audio/
│   └── tui/
│
├── docs 
│   ├── specs/
│   ├── specs/
│   └── tasks/
├── AGENTS.md
├── README.md
├── go.mod
└── go.sum

## Testing

Knob uses Go's standard testing package, prioritizing simple, deterministic, and maintainable tests.

### Testing Guidelines

- Test-Driven Development (TDD) is mandatory. Always write a failing test before implementing new functionality or fixing a bug. Follow the Red-Green-Refactor cycle and use the test-driven-development skill when available.
- Place test files alongside their corresponding source files using the *_test.go convention.
- Prefer table-driven tests when validating multiple scenarios.
- Test behavior rather than implementation details.
- Keep tests independent, isolated, and deterministic.
- Prefer simple fakes over external mocking frameworks.
- Cover error handling and edge cases.
- Never modify tests solely to make a failing implementation pass.
- Avoid external testing dependencies unless explicitly justified.

## Documentation

All technical documentation must be stored in the docs/ directory.

### Documentation Structure

- docs/specs/ - Feature specifications, requirements, and expected behavior.
- docs/plans/ - Implementation plans and task breakdowns.
- docs/tasks/ - Individual implementation tasks derived from plans. A task represents the smallest unit of implementation.
- docs/architecture/ - Architecture documentation and technical design decisions.
- docs/decisions/ - Architecture Decision Records (ADRs).

### Documentation Hierarchy

- Specification: Defines what must be implemented and why.
- Plan: Defines how a specification will be implemented.
- Task: Defines an atomic, focused, and independently verifiable unit of implementation within a plan.
