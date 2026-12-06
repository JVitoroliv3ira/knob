# Task 004-3 — Terminal viewport integration

- **Plan:** [SPEC-004 implementation plan](../plans/plan-004-tui-layout-refinement.md)
- **Prerequisite:** [004-2 — Responsive device list](task-004-2-responsive-device-list.md)
- **Files:** Modify `cmd/knob/main.go` and `cmd/knob/main_test.go`.

## Interfaces

- Keep `run(stderr io.Writer, discover tui.DiscoverFunc, opts ...tea.ProgramOption) int` and the existing discovery and shutdown contracts.

## Steps

- [ ] **Red:** Replace `TestRunQuitsOnQ` with table-driven `TestRunRestoresTerminalOnQuit` for inputs `q` and `\x03`. Keep fake discovery, bounded context, and output buffers. In both cases assert exit status 0, empty stderr, `Knob` in the output, and `ansi.SetAltScreenSaveCursorMode` followed by `ansi.ResetAltScreenSaveCursorMode`. Do not change the executable name or the CLI error prefix.
- [ ] **Verify Red:** Run `go test ./cmd/knob -run '^TestRunRestoresTerminalOnQuit$' -count=1`. Expect failure due to missing alternate-screen sequences.
- [ ] **Green:** Pass `tea.WithAltScreen()` to `tea.NewProgram` before the injected options. Preserve context cancellation and let Bubble Tea restore the previous buffer on shutdown.
- [ ] **Verify Green:** Format the changed Go files, repeat the focused test, and run `go test ./...`. Expect both to pass. Carry out the [plan's final validation](../plans/plan-004-tui-layout-refinement.md#validation), reporting the automated and interactive results separately.
