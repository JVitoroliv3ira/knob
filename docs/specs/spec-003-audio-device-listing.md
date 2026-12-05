# SPEC-003 — Audio device listing

## Metadata

- **Status:** Draft
- **Dependencies:** [SPEC-001 — Project bootstrap](spec-001-project-bootstrap.md), [SPEC-002 — Audio device discovery](spec-002-audio-device-discovery.md)

## Context

Knob can discover eligible audio endpoints, but its terminal interface does not yet display them. Users need a quick way to see which inputs and outputs are available in their current audio session without changing any audio settings.

## Objective

Provide a readable, keyboard-driven, read-only view of the current session's audio inputs and outputs.

## Scope

### In Scope

- Listing the endpoints defined by SPEC-002, grouped into **Outputs** and **Inputs** tabs with device counts.
- Displaying the active audio backend, each endpoint's display name, and fixed examples for volume and mute.
- Keyboard navigation, visible selection, and layouts that adapt to the terminal dimensions.

### Out of Scope

- A separate device description field or description line.
- Reading or displaying actual device volume, mute state, which devices are in use, or which devices are system defaults.
- Adjusting volume, toggling mute, or changing the default device.
- Application-level audio controls, search, advanced navigation, or modal navigation.
- Manual refresh, background polling, and live updates for device or state changes.
- Supporting additional audio backends or operating systems.

## Functional Requirements

- **FR-001:** Load a single snapshot when the TUI starts. Show a loading state while the request is pending without blocking keyboard input. If discovery fails, show a readable error instead of an empty or partial list. The user must be able to quit while loading or after a failure.
- **FR-002:** The header must show `knob` and the active audio backend's display label when known (for example, `PipeWire` on the initial supported setup). When the backend cannot be identified, show `Backend unavailable` rather than claiming a backend is active.
- **FR-003:** Show both tabs with counts after a successful load, including a count of zero when applicable. Start on **Outputs**, even if it is empty. Show only the active category's endpoints, in the order supplied by the audio layer.
- **FR-004:** For every endpoint in either tab, show its normalized display name, `50% (example)` with a half-filled horizontal bar, and `Unmuted (example)`. These fixed examples do not reflect actual device state and require no additional per-device fields or backend queries. Do not show a separate description or badges such as `Active`, `In use`, or `Default`, and do not infer device usage or default status from the discovery result. The audio layer provides the backend label separately from per-device data.
- **FR-005:** Select the first endpoint on entering a non-empty tab for the first time. `j` moves down and `k` moves up, stopping at the list boundaries. Visually distinguish the selected endpoint and keep it visible when scrolling or resizing. Selection is keyboard focus within the TUI only; it does not indicate or change audio routing or the system default. An empty tab has no selection and shows `No output devices` or `No input devices` as appropriate.
- **FR-006:** `Tab` toggles between **Outputs** and **Inputs**, restoring the previous selection in each tab. `q` and `Ctrl+C` quit. The help bar must advertise `j`/`k`, `Tab`, and `q`.

## Layout

1. **Header:** application name and backend label.
2. **Tab bar:** active tab, inactive tab, and their device counts.
3. **Device list:** an endpoint's name and fixed mute example, followed by the half-filled bar and fixed volume example. The `❯` marker identifies keyboard selection only.
4. **Help bar:** keyboard shortcuts.

```text
 knob                                        PipeWire

 [ Outputs (3) ]   Inputs (2)

 ────────────────────────────────────────────────────

 ❯ Built-in Audio                 Unmuted (example)
   ██████████░░░░░░░░░░                50% (example)

   USB Headset                    Unmuted (example)
   ██████████░░░░░░░░░░                50% (example)

   HDMI Output                    Unmuted (example)
   ██████████░░░░░░░░░░                50% (example)

 ────────────────────────────────────────────────────

 j/k Navigate    Tab Switch    q Quit
```

The mockup is illustrative; spacing, separators, colors, and bar width may adapt to the terminal.

## Non-Functional Requirements

- **NFR-001:** Keep the interface minimal and keyboard-first. Use a consistent layout for inputs and outputs, and distinguish the active tab and selected device without relying on color alone.
- **NFR-002:** Adapt to terminal size without horizontal overflow. Shorten bars and truncate long names as needed; if a bar does not fit, retain `50% (example)`. Scroll lists that exceed the available height.
- **NFR-003:** Keep discovery and endpoint normalization in `internal/audio`. The TUI must consume normalized data without invoking or interpreting backend commands.
- **NFR-004:** Verify navigation, rendering, and load states using deterministic tests that do not depend on audio hardware or a running audio service.

## Edge Cases

- An empty category remains selectable. If both categories are empty after a successful request, both counts are zero and each tab shows its own empty-state message.
- Duplicate display names remain separate entries. Use the normalized device ID when identity is needed.

## Acceptance Criteria

- [ ] **AC-001:** A successful snapshot with inputs and outputs displays the active backend, correct counts, and the output list with its first endpoint selected. Switching to **Inputs** displays only inputs.
- [ ] **AC-002:** Every device in both tabs shows its display name, `50% (example)` with a half-filled bar in the full layout, and `Unmuted (example)`. No separate description or in-use or default-device badge is shown.
- [ ] **AC-003:** `j` and `k` move one position at a time without wrapping. `Tab` restores each category's previous selection. Long lists scroll to keep the selection visible, and duplicate display names can be selected independently.
- [ ] **AC-004:** Empty categories display a zero count and a category-specific message. Loading and discovery failure are visibly distinct from a successful empty result, and quit works in all three states.
- [ ] **AC-005:** Resizing to a narrow terminal does not cause horizontal overflow; device names and bars adapt while `50% (example)` remains readable in the compact layout. Selection and the active tab are distinguishable without color.
- [ ] **AC-006:** The listing renders both fixed examples using the normalized device data from SPEC-002, without additional per-device fields or backend queries for device state.
- [ ] **AC-007:** Moving keyboard selection changes only the highlighted row, not which device is in use or is the system default. Opening and navigating the listing does not change audio settings or trigger additional discovery requests.

## Constraints

- Follow [AGENTS.md](../../AGENTS.md) and the project conventions established by SPEC-001.
- Use the session endpoint and support boundaries defined by SPEC-002; do not include sink monitors or expand backend support as part of listing.
- Keep the feature read-only. Backend-specific commands and data formats are left to the implementation plan, not the TUI contract.

## References

- [AGENTS.md](../../AGENTS.md)
- [SPEC-001 — Project bootstrap](spec-001-project-bootstrap.md)
- [SPEC-002 — Audio device discovery](spec-002-audio-device-discovery.md)
