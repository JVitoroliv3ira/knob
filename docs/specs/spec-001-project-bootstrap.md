# SPEC-001 — Project bootstrap

## Metadata

- **Status:** Draft
- **Dependencies:** None

## Context

Knob is a lightweight command-line application designed to manage system audio input and output devices through an interactive terminal user interface (TUI).
Before implementing audio management features, the project requires a solid technical foundation that establishes its initial structure, dependencies, architectural boundaries, and development workflow.

## Objective

Establish a minimal, functional, and testable foundation for Knob, following the architectural principles and development guidelines defined in AGENTS.md.

## Scope

### In Scope

- Go module inicialization.
- Initial project structure.
- Bubble Tea and Lip Gloss dependencies.
- Application entry point.
- Minimal functional terminal user interface.
- Application initialization and graceful shutdown.
- Testing infrastructure.
- Basic development commands.
- Initial project documentation.

### Out of Scope

- Audio device discovery.
- Audio backend integration.
- Volume control.
- Mute control.
- Default audio device selection.
- Audio state synchronization.
- Persistent configuration.
- Advanced TUI components.
- Distribution and packaging.

## Functional Requirements

- FR-001: The project must be initialized as a Go module.
- FR-002: The application must provide a single executable named knob.
- FR-003: The application must initialize an interactive terminal user interface using Bubble Tea.
- FR-004: The initial interface must display the application name.
- FR-005: The interface must use Lip Gloss for basic styling.
- FR-006: The application must support graceful termination through keyboard input.
- FR-007: The project must provide documented commands for building, running, and testing the application.

## Non-Functional Requirements

- NFR-001: The project must follow a lightweight and modular architecture.
- NFR-002: The TUI must remain independent of the underlying audio backend.
- NFR-003: External dependencies must be kept to a minimum.
- NFR-004: Test-Driven Development (TDD) must be followed when implementing application behavior.
- NFR-005: Tests must use Go's standard testing package.
- NFR-006: The initial application must not require access to audio devices or system audio services.
- NFR-007: Source code must follow standard Go formatting and conventions.

## Acceptance Criteria

- [ ] AC-001: The Go module is properly initialized.
- [ ] AC-002: The application builds successfully.
- [ ] AC-003: Running the application opens an interactive TUI.
- [ ] AC-004: The application name is rendered using Lip Gloss.
- [ ] AC-005: The application can be terminated through keyboard input without errors.
- [ ] AC-006: The initial application behavior is covered by automated tests.
- [ ] AC-007: All tests pass when running go test ./....
- [ ] AC-008: Static analysis passes when running go vet ./....
- [ ] AC-009: All Go source files are properly formatted.
- [ ] AC-010: The README documents how to build, run, and test the application.
- [ ] AC-011: The application operates without requiring an audio backend.

## Constraints

- Follow the instructions defined in AGENTS.md.
- Use Go, Bubble Tea, and Lip Gloss as the initial technology stack.
- Follow the Model-Update-View pattern provided by Bubble Tea.
- Avoid premature abstractions and unnecessary architectural layers.
- Do not introduce audio management functionality within this specification. ...

## References

[AGENTS.md](../../AGENTS.md)
