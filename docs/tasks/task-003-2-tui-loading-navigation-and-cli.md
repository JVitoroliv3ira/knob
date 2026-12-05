# Task 003-2 — TUI loading, navigation, and CLI

- **Plan:** [SPEC-003 implementation plan](../plans/plan-003-audio-device-listing.md)
- **Prerequisite:** [Task 003-1](task-003-1-backend-identification-and-snapshot.md)
- **Files:** Modify `internal/tui/model.go`, `internal/tui/model_test.go`, `cmd/knob/main.go`, and `cmd/knob/main_test.go`; create `internal/tui/view.go` and `internal/tui/view_test.go`.

## Interfaces

- Consumes `audio.Snapshot`, `audio.Device`, and `audio.Discover(context.Context) (audio.Snapshot, error)`.
- Produces `type DiscoverFunc func(context.Context) (audio.Snapshot, error)` in `tui`, `func tui.New(ctx context.Context, discover DiscoverFunc) tea.Model`, and `func run(stderr io.Writer, discover tui.DiscoverFunc, opts ...tea.ProgramOption) int` in `main`.

## Steps

- [ ] Write `TestListingLoadStates`. Before running the `Init` command, assert zero discovery calls and the text `knob`, `Backend unavailable`, and `Loading audio devices…`. After successful completion, expect `PipeWire`, `[ Outputs (2) ]`, `Inputs (1)`, outputs in their original order and `❯` on the first. Errors with either an empty label or `PipeWire` show `Discovery failed:` and a readable detail, not tabs, devices (even if supplied by a fake), or empty-list copy. No update or key returns another discovery command.
- [ ] Write `TestListingTabNavigation`, `TestListingEmptyCategories`, and `TestListingQuitsInAllStates`. Assert that two outputs with one display name and distinct IDs are selected independently, `j`/`k` stop at both ends, and `Tab` restores both selections and shows only the active category. For an initially empty output tab and for two empty tabs, assert the counts and category-specific copy with no selection. Switching through an empty tab must preserve the nonempty tab’s selection. Verify `q` and `Ctrl+C` during loading, successful empty listing, and failure; keep the unbound-key test.
- [ ] Write a view test that displays both tabs in turn using fixtures with only `ID`, `Name`, and `Direction`. Assert both example labels per visible device, equal filled and empty bar segments, and no description line or state badges.
- [ ] Adapt the existing CLI tests to inject a fake and expect lowercase `knob`. Write `TestRunCancelsDiscoveryOnQuit`: the fake signals entry and waits for context cancellation; use an `io.Pipe` to send `q` only after entry, with a watchdog and no sleeps. Expect canceled discovery, status 0, and no stderr.
- [ ] Run `go test ./internal/tui ./cmd/knob -count=1`. Expect Red because loading, rendering, navigation, and the injection interfaces are missing.
- [ ] Use `Init` to return one `tea.Cmd` that calls discovery and delivers a private result message. Accept it only while loading. On success, group by direction without sorting; use positions within the fixed snapshot, not names, for identity. Start on Outputs and at index zero in nonempty tabs (`-1` otherwise). On error, show the known label if provided and discard devices. Render the full-width view with Lip Gloss, active tab brackets, `❯`, `█`/`░` example bar, and `j/k Navigate    Tab Switch    q Quit`.
- [ ] Wire `audio.Discover` in `main`. `run` creates the discovery context and defers cancellation on all return paths. Keep Bubble Tea options injectable. Discovery errors stay in the TUI; program errors still print `knob:` to stderr and return 1.
- [ ] Format and rerun the focused tests and `go test ./...`. Expect both to pass before starting responsive layout.
