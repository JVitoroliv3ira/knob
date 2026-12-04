# Task 001-2 — CLI, documentation, and verification

- **Plan:** [Project Bootstrap Implementation Plan](../plans/plan-001-project-bootstrap.md)
- **Spec:** [SPEC-001 — Project bootstrap](../specs/spec-001-project-bootstrap.md)
- **Prerequisite:** [Task 001-1 — Go module and TUI model](task-001-1-go-module-and-tui-model.md).

## Deliverable

Build and run the `knob` executable, document the development commands and quit shortcuts, and verify the bootstrap against SPEC-001. Follow the parent plan's global constraints.

- **Files to create:** `cmd/knob/main.go`, `cmd/knob/main_test.go`.
- **Files to modify:** `README.md`, `.gitignore`.

**Interfaces:** Consumes `tui.New() tea.Model`. Produces `func run(stderr io.Writer, opts ...tea.ProgramOption) int`, `func main()`, and the `knob` executable.

## Steps

1. [ ] Write `TestRunQuitsOnQ` and `TestRunReportsProgramError` in `cmd/knob/main_test.go`. For success, pass `tea.WithInput(strings.NewReader("q"))`, a `bytes.Buffer` for output, `tea.WithoutSignalHandler()`, and a context with a deadline. Assert status 0, empty stderr, and output containing `Knob`. For failure, pass a pre-canceled context, `tea.WithInput(nil)`, `tea.WithOutput(io.Discard)`, and `tea.WithoutSignalHandler()`. Assert status 1 and a diagnostic on stderr without matching Bubble Tea's internal wording.
2. [ ] Run `go test ./cmd/knob`. Confirm Red: the test build fails because `run` is undefined.
3. [ ] Implement `run(stderr io.Writer, opts ...tea.ProgramOption) int` in `cmd/knob/main.go`. Call `tea.NewProgram(tui.New(), opts...).Run()`. Return 0 on success; on failure, write `knob: <error>` to stderr and return 1. Implement `main()` with `os.Exit(run(os.Stderr))`.
4. [ ] Format the CLI files with `gofmt` and run `go test ./cmd/knob`. Confirm both execution paths pass without a real terminal.
5. [ ] Update `README.md` with the Go 1.25.0+ prerequisite and the commands `go build -o ./knob ./cmd/knob`, `./knob`, `go run ./cmd/knob`, and `go test ./...`. Document `q`, `Ctrl+C`, and that no audio device or service is required. Add `/knob` to `.gitignore`.
6. [ ] Run the [parent plan's acceptance checks](../plans/plan-001-project-bootstrap.md#validation), including the interactive smoke test. Review the changed files and dependency diff against the spec. This is the second commit checkpoint if commits are authorized.
