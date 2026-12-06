# Task 004-4 — Footer badge and minimum viewport

- **Plan:** [SPEC-004 implementation plan](../plans/plan-004-tui-layout-refinement.md)
- **Prerequisite:** [004-3 — Terminal viewport integration](task-004-3-terminal-viewport-integration.md)
- **Files:** Modify `internal/tui/layout.go`, `internal/tui/styles.go`, `internal/tui/view.go`, `internal/tui/view_test.go`, `internal/tui/model.go`, and `internal/tui/model_test.go`.

## Interfaces

- Consumes the existing model, `frameLayout`, and responsive `renderListing` from tasks 004-1 and 004-2.
- Keeps `renderView(m model) string`, `layoutFor(width, height int) frameLayout`, and `frameLayout.tooSmall() bool` as the view/layout contracts.
- Does not change discovery, CLI lifecycle, audio behavior, or keyboard bindings.

## Steps

- [ ] **Red — minimum viewport:** Update `TestTooSmallView` and resize/model tests to require at least `width >= 32 && height >= 10`. Assert that `31×10` and `32×9` show `Terminal too small`, while `32×10` shows the complete header, both tabs, selected device, both complete example labels, backend badge, and shortcuts without overflow. Assert `!` still fits at `1×1` and `q`/`Ctrl+C` remain available while undersized. In `TestWordmarkAtViewportLeft`, assert `Knob` begins at the top-left text position at both wide and compact supported widths, without changing its style or spacing.
- [ ] **Red — footer placement:** Add a footer rendering test for a wide viewport where shortcuts and the backend badge share the final row, and a compact/minimum viewport where the badge occupies the row immediately above the shortcuts. Assert that shortcuts remain on the final terminal row, the badge text is present and readable without color, no line exceeds the viewport width, and the backend is no longer shown in the header.
- [ ] **Red — resize preservation:** Update the existing resize tests for the new threshold. Load a single fake snapshot, preserve active tab and both selections through resize below 32×10 and back, and confirm navigation is ignored while undersized without rediscovery.
- [ ] **Verify Red:** Run `go test ./internal/tui -run 'Test(TooSmallView|FooterBackendBadge|ResizePreservesTabAndSelection|DiscoveryFinishesWhileTooSmall)$' -count=1`. Expect failures for the old minimum/header/footer layout, not compilation errors.
- [ ] **Green — footer and styles:** Move the sanitized backend label out of the header into a Lip Gloss badge with pink background and contrasting dark foreground. Keep it identifiable without color. Render shortcuts on the final row; place the badge beside them when the combined content fits, otherwise place the badge on the preceding row. Keep the loading footer shortcut-only until a backend label is known. If a backend label is present with a discovery error, continue to show it in the badge.
- [ ] **Green — minimum size:** Change the shared minimum to 32 columns × 10 rows, update model navigation guarding to use that shared layout rule, and render the minimum requirement in the warning when it fits. Keep the `1×1` fallback as `!`. Ensure footer wrapping is included in the body-row budget so the list does not overwrite or displace the footer.
- [ ] **Verify Green:** Format changed Go files, repeat the focused command, and run `go test ./internal/tui -count=1`.
