# SPEC-006 — Audio device state display

## Metadata

- **Status:** Draft
- **Dependencies:** [SPEC-003 — Audio device listing](spec-003-audio-device-listing.md), [SPEC-004 — TUI layout refinement](spec-004-tui-layout-refinement.md), [SPEC-005 — Audio device state](spec-005-audio-device-state.md)
- **Plan:** [SPEC-006 implementation plan](../plans/plan-006-audio-device-state-display.md)

## Context

The discovery snapshot already contains each device's configured level and mute state, plus the resolved system default ID for each direction. The TUI still shows fixed `50% (example)` and `Unmuted (example)` labels and does not identify the defaults. Users need to read the session's configured state without leaving the device list or mistaking keyboard focus for the system default.

## Objective and Approach

Show the observed state on each visible device item in the existing Outputs and Inputs tabs. Inline display makes the values available while browsing; a separate details screen would hide them behind another interaction. This spec replaces SPEC-004's example labels while preserving its layout guarantees and uses the normalized snapshot contract from SPEC-005.

## Scope

### In Scope

- Configured output volume, configured input gain, mute state for both directions, and the resolved system defaults.
- Text labels for unknown state and a level bar in the standard layout.

### Out of Scope

- Changing volume, gain, mute, or system defaults.
- Input signal levels, playback activity, and recording activity.
- Manual refresh, polling, live updates, new shortcuts, new backends, and new dependencies.

## Functional Requirements

- **FR-001:** Show `Volume: <n>%` for outputs and `Gain: <n>%` for inputs. Keep fractional values visible and do not clamp the displayed number to 100%. Show configured level even when muted. An unavailable level is `Volume: unknown` or `Gain: unknown`, not `0%`.
- **FR-002:** Show `Muted`, `Unmuted`, or `Mute unknown`, independently of the level. A missing mute value is not unmuted. The text must make the distinction without color.
- **FR-003:** Show `[Default]` before the name only when the device's normalized ID matches the non-empty default ID for its direction. Do not infer a default from name, list order, activity, or keyboard focus; show no fallback for an unresolved ID. Keep `❯` as the separate focus marker: `❯ [Default] Speakers` is valid.
- **FR-004:** At 48 columns or more, retain two lines per item: focus/default/name and mute on the first, level bar and level text on the second. The 20-cell bar is empty at `0%`, fills across `0–100%`, and stays full above `100%` without limiting the text. Omit the bar for unknown levels, keeping column alignment. Below 48 columns, retain three lines per item: focus/default/name, mute, and level, with no bar. Truncate the sanitized name before clipping markers or labels. At 32 columns × 10 rows, keep both tabs, the selected item and its complete indicators, the backend badge, and shortcuts visible without overflow. Below that minimum, retain the existing size warning.

## Non-Functional Requirements

- **NFR-001:** Render only the normalized snapshot from the single startup discovery. Do not parse backend data or IDs, query the backend during rendering, reorder devices, or change initial focus, tab navigation, scrolling, resize behavior, loading, empty, failure, or quit behavior.
- **NFR-002:** Keep the application read-only. Use the existing Go, Bubble Tea, Lip Gloss, and ANSI tooling without new dependencies. Follow [AGENTS.md](../../AGENTS.md), including Red–Green–Refactor and deterministic tests that do not require hardware, an audio service, or `pactl`.

## Acceptance Criteria

- [ ] **AC-001 (FR-001, FR-002):** A muted output at `110%` shows `Volume: 110%` and `Muted`; an input at `40.5%` shows `Gain: 40.5%`. Known zero and unmuted show `0%` and `Unmuted`; an unknown level or mute shows its own unknown label without hiding the other field.
- [ ] **AC-002 (FR-003):** With duplicate names, only the matching ID in each direction shows `[Default]`. Moving focus changes `❯` but not which device is marked as default; both markers appear together when the default has focus. Empty or unmatched default IDs never mark another device.
- [ ] **AC-003 (FR-004):** In standard mode, `0%`, `25%`, and `110%` fill 0, 5, and 20 cells; unknown levels show no bar and status/level columns stay aligned. In compact mode, no item shows a bar. At 32×10, with a long selected name and two-line tab bar, both tabs, the selected item's complete indicators, and the footer fit. Resizing below the minimum shows the existing warning.
- [ ] **AC-004 (NFR-001, NFR-002):** A fake discovery result flows through Bubble Tea from startup to both tabs. Switching tabs, moving focus, and resizing do not trigger another discovery. Existing loading, failure, empty, and quit regressions pass. When a supported PipeWire session is available, a read-only smoke check compares both tabs with the session state observed at launch.
