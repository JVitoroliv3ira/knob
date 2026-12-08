# SPEC-005 — Audio device state

## Metadata

- **Status:** Draft
- **Dependencies:** [SPEC-002 — Audio device discovery](spec-002-audio-device-discovery.md), [SPEC-003 — Audio device listing](spec-003-audio-device-listing.md)

## Context

Knob discovers the audio endpoints in the current session, but the device snapshot contains only their identities, display names, and directions. The TUI still displays fixed examples for volume and mute. Future features need actual device state without interpreting backend-specific data or confusing keyboard focus with the system default.

## Objective

Make the current audio session's output volume, input gain, mute state for both directions, and default devices available to consumers in the existing read-only, in-memory discovery snapshot. The audio service is the source of truth. A snapshot records what one discovery request observed; it is not a live view, and its queries need not reflect the same instant.

## Scope

### In Scope

- Configured volume for each output, configured gain for each input, and mute state for both.
- The system default output and default input, when each can be matched to an eligible endpoint in the snapshot.
- Normalized state for the existing Linux setup with PipeWire and `pipewire-pulse`.

### Out of Scope

- Changes to TUI rendering, navigation, or the example volume and mute labels.
- Input signal levels or detection of playback or recording activity.
- Changing volume, gain, mute state, or system defaults.
- Persistence across launches, manual refresh, polling, live updates, or additional backends.

## Functional Requirements

- **FR-001:** Provide each output's configured volume and each input's configured gain as percentages of the backend's nominal level. For a device with multiple channels, report the arithmetic mean of the channel percentages, with equal weight for each channel. Preserve percentages above 100%; do not clamp them.
- **FR-002:** Provide each input's and output's actual mute state separately from its configured gain or volume. A muted device can still have a nonzero gain or volume.
- **FR-003:** Expose at most one default device ID per direction. Resolve each backend-reported default by backend identity and direction to the corresponding normalized ID in the snapshot, never by display name. Default status is independent of current playback, recording, and TUI keyboard focus.
- **FR-004:** If optional state is missing or invalid, report the affected value as unknown without discarding an otherwise valid endpoint or its other known state. A missing or invalid channel percentage makes the device-level percentage unknown; do not average a subset of its channels. Known `0%` and known unmuted must remain distinguishable from unknown.
- **FR-005:** Leave a direction's default ID unset if the backend does not report a usable default or if it does not match an eligible endpoint in that direction. This includes devices that disappear between queries and excluded sink monitors. Do not select a fallback device or affect the other direction's default.

## Non-Functional Requirements

- **NFR-001:** Keep backend queries, identity matching, and normalization in `internal/audio`. Consumers must not have to interpret backend-specific values or parse normalized IDs.
- **NFR-002:** Preserve discovery's existing error classifications, cancellation and request-wide deadline behavior. A failed query or invalid discovery response must not return a successful or partial device list or any device state. Missing or invalid optional state in an otherwise valid response does not count as a discovery failure. A successful empty discovery remains valid.
- **NFR-003:** Use deterministic Go tests with fakes or fixtures. Automated tests must not require audio hardware, a running audio service, or a local `pactl` executable. Follow [AGENTS.md](../../AGENTS.md), including its TDD requirements.

## Acceptance Criteria

- [ ] **AC-001 (FR-001):** Two outputs report their own configured volume: one with a single channel at `25%` reports `25%`; another with channels at `80%` and `140%` reports `110%`.
- [ ] **AC-002 (FR-001, FR-002, FR-004):** A muted input with channels at `40%` and `60%` reports `50%` gain and muted. An unmuted input configured at `0%` reports known `0%` and unmuted. An input with an invalid channel percentage and a valid mute state reports unknown gain and retains its mute state. An input with valid gain and missing or invalid mute state retains its gain and reports unknown mute. A muted output configured at `70%` reports `70%` and muted. An unmuted output with missing volume remains listed with unknown volume and known unmuted state. An output with valid volume and missing or invalid mute state retains its volume and reports unknown mute.
- [ ] **AC-003 (FR-003, NFR-001):** When multiple endpoints share a display name, each reported default resolves to the correct normalized ID and direction, even when no audio is playing or recording. Consumers receive the normalized values and IDs without needing backend-specific data.
- [ ] **AC-004 (FR-005, NFR-002):** An absent or malformed default, an endpoint no longer listed, and an excluded sink monitor each leave the affected direction's default unset without clearing a valid default for the other direction. Successful empty listings contain no devices and no default IDs.
- [ ] **AC-005 (NFR-002, NFR-003):** Fixture-based tests verify that query failures, invalid discovery responses, cancellation, and deadline expiry return errors without partial device data or default IDs. These tests and the normalization tests run without a real audio service, audio hardware, or `pactl`.
- [ ] **AC-006 (FR-001–FR-003):** On a supported PipeWire session, a manual smoke check compares the audio-layer snapshot against the session's configured output volume, input gain, mute state in both directions, and defaults. The check does not change system settings or rely on any new TUI rendering.
