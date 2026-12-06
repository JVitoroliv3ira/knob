# Task 004-1 — TUI frame and minimum size

- **Plan:** [SPEC-004 implementation plan](../plans/plan-004-tui-layout-refinement.md)
- **Prerequisites:** None. Record the Go baseline from the plan before writing tests.
- **Files:** Create `internal/tui/layout.go` and `internal/tui/styles.go`. Modify `internal/tui/view.go`, `internal/tui/view_test.go`, `internal/tui/model.go`, `internal/tui/model_test.go`, and `go.mod`.

## Interfaces

- Consumes the existing `model` and its normalized snapshot. `New` and `DiscoverFunc` are unchanged.
- Produces `layoutFor(width, height int) frameLayout`; `frameLayout` stores `width`, `height`, and `panelWidth` and exposes `tooSmall() bool` and `bodyRows(header, footer string) int`. `renderFrame(l frameLayout, header, body, footer string) string` composes the frame; `renderView(m model) string` renders it for `View()`. Task 004-2 consumes the panel width and body row budget.

## Steps

- [ ] **Red — frame:** In `TestFrameRegions`, for `80×24` and `120×12`, assert that the output has exact viewport height, no line exceeds its width, and `Knob`, the secondary backend label, and content start at the panel's left edge. Check loading, discovery error, empty list, and one-device states. The footer is the last line in each; loading and error advertise only quit. Update the legacy `knob` assertion to `Knob`.
- [ ] **Red — warning:** In `TestTooSmallView`, assert `Terminal too small` replaces the list and tabs at `23×8` and `24×7`, and `!` fits at `1×1`. Replace obsolete below-minimum list assertions; keep width and scroll regressions at supported dimensions.
- [ ] **Red — state:** In `TestResizePreservesTabAndSelection`, load once via fake discovery, select the second item on both tabs, and leave Inputs active. Resize below minimum, send `j`, `k`, and `Tab`, and return to `24×8`; assert Inputs remains active, both selections remain on the second item, no navigation or resize command is returned, and discovery was called exactly once. In `TestDiscoveryFinishesWhileTooSmall`, deliver a successful result while undersized and assert it is shown upon expansion without rediscovery. Extend `TestListingQuitsInAllStates` to assert `tea.QuitMsg` for both keys while loading, after error or success, and while undersized.
- [ ] **Verify Red:** Run `go test ./internal/tui -run 'Test(FrameRegions|TooSmallView|ResizePreservesTabAndSelection|DiscoveryFinishesWhileTooSmall|ListingQuitsInAllStates)$' -count=1`. Expect failures for the missing frame/size behavior, not compilation errors.
- [ ] **Green — layout:** Clamp display dimensions to at least one cell/row; support only `width >= 24 && height >= 8`. Set panel width to `min(width, 72)`. Use two header lines (`Knob` in bold accent with spacing, backend in a secondary style) and one footer line. Reserve both regions before passing the remaining rows to the existing list, and use Lip Gloss to align and center the panel and fill the gap above the footer. Centralize the styles and the 48-cell standard/compact breakpoint. Render `j/k Navigate   Tab Switch   q / Ctrl+C Quit` in standard, `j/k Move · Tab · q Quit` in compact, and `q / Ctrl+C Quit` while loading or after error. Render the warning alone below the limit, truncating by cells as needed; use `!` at one cell. Promote Lip Gloss v1.1.0 to a direct dependency without updating versions.
- [ ] **Green — model:** Route `View()` through `renderView`; handle quit before guarding navigation with `tooSmall()`. Continue to process window-size and load messages normally. Leave the final responsive tab and device row design to 004-2.
- [ ] **Verify Green:** Format changed Go files, repeat the focused command, and run `go test ./internal/tui -count=1`. Expect both to pass.
