# Task 001-1 — Go module and TUI model

- **Plan:** [Project Bootstrap Implementation Plan](../plans/plan-001-project-bootstrap.md)
- **Spec:** [SPEC-001 — Project bootstrap](../specs/spec-001-project-bootstrap.md)
- **Prerequisites:** None.

## Deliverable

Initialize the Go module and provide a testable Bubble Tea model that displays `Knob` using Lip Gloss and handles keyboard exit without an audio backend. Follow the parent plan's global constraints.

**Files to create:** `go.mod`, `go.sum`, `internal/tui/model.go`, `internal/tui/model_test.go`.

**Interface:** `func New() tea.Model` in `internal/tui`, used by Task 001-2.

## Steps

1. [ ] Initialize the module and pin the dependencies before implementing behavior:
   ```sh
   go mod init github.com/JVitoroliv3ira/knob
   go mod edit -go=1.25.0
   go get github.com/charmbracelet/bubbletea@v1.3.10 github.com/charmbracelet/lipgloss@v1.1.0
   ```
2. [ ] Write `TestInitialViewShowsApplicationName` in `internal/tui/model_test.go`. Assert `strings.Contains(New().View(), "Knob")` without requiring ANSI output. Write table-driven `TestUpdateKeyboard`: `tea.KeyRunes` with `q` and `tea.KeyCtrlC` each return a non-nil command that yields `tea.QuitMsg`; `tea.KeyRunes` with `x` returns a nil command.
3. [ ] Run `go test ./internal/tui`. Confirm Red: the test build fails because `New` is undefined, not because dependency setup failed.
4. [ ] Implement `func New() tea.Model` in `internal/tui/model.go`. Use a stateless model: `Init` returns `nil`, `Update` returns `tea.Quit` only for the documented shortcuts, and `View` renders `Knob` with basic Lip Gloss styling such as bold text.
5. [ ] Format the TUI files with `gofmt` and run `go mod tidy`. Verify that `go list -m` prints `github.com/JVitoroliv3ira/knob` and `go test ./internal/tui` passes. This is the first commit checkpoint if commits are authorized.
