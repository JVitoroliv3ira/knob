# SPEC-002 — Audio device discovery

## Metadata

- **Status:** Done
- **Dependencies:** [SPEC-001 — Project bootstrap](spec-001-project-bootstrap.md)

## Context

Knob needs to discover audio inputs and outputs before it can list or manage them. The operating system alone does not determine how to discover them: Linux installations can use different audio services, and the endpoints visible to Knob depend on the current audio session.

The first supported setup is Linux with PipeWire and its PulseAudio compatibility service (`pipewire-pulse`). Discovery enumerates the endpoints exposed by that session, not the machine's physical audio hardware. The audio layer normalizes these endpoints so consumers do not need to know which service provided them.

## Objective

Provide on-demand discovery of audio inputs and outputs on the initial Linux setup and return a common device representation that can be reused when other backends or operating systems are added.

## Scope

### In Scope

- On-demand discovery of audio input and output endpoints on Linux with PipeWire and `pipewire-pulse`.
- A normalized device representation and defined success and failure behavior for downstream consumers.
- An audio-layer boundary that allows additional discovery backends without changing the consumer contract.

### Out of Scope

- TUI integration and rendering, which are covered by SPEC-003.
- Native PipeWire access, direct ALSA access, standalone PulseAudio as a supported setup, and support for other operating systems.
- Automatic fallback between backends, endpoint-change subscriptions, and continuous polling.
- Volume, mute, default-device state or selection, and persistent endpoint identity.

## Functional Requirements

- FR-001: The initial backend must query the current audio session using `pactl --format=json list sinks` and `pactl --format=json list sources`.
- FR-002: Discovery must map sinks to outputs and sources to inputs. It must exclude sources identified by backend metadata as sink monitors, not by their names. Virtual endpoints that are not sink monitors must remain eligible.
- FR-003: Each endpoint must have an opaque ID, a display name, and a direction of `input` or `output`. Display names may repeat; consumers must not use them as identifiers. IDs must be unique within a result, including across directions, and repeatable for an unchanged endpoint on the same backend within the same audio session. IDs are not guaranteed to survive a reconnect or service restart.
- FR-004: Each successful request must return a fresh listing based on both queries. The queries need not reflect the same instant. A direction may have no endpoints, and an empty result is valid when both queries succeed. If either query fails, discovery must return an error and no partial list.
- FR-005: Discovery must distinguish an unsupported operating system, a missing `pactl` executable, an inaccessible audio service, and an invalid response from a query. It must not report any of these failures as a successful empty result.
- FR-006: Backend selection must consider both the operating system, which determines eligible backends, and availability in the current session, which determines whether an eligible backend can be used. The first release must provide only the `pactl` backend and must not attempt a fallback.

## Non-Functional Requirements

- NFR-001: `internal/audio` must own backend selection and normalization. Adding a backend must not require consumers to interpret backend-specific data, change the device representation, or know how discovery is performed.
- NFR-002: Discovery must honor caller cancellation and enforce a finite deadline for the whole request, including both queries. Cancellation or timeout must not return a successful or partial result.
- NFR-003: Automated tests must use Go's standard testing package with fakes or fixtures and must not require access to an audio service, audio hardware, or a local `pactl` executable.

## Acceptance Criteria

- [ ] AC-001: Given valid sink and source responses, discovery returns normalized endpoints with the expected display names and directions. Endpoints sharing a display name have distinct IDs, and unchanged endpoints keep their IDs on repeated calls within the same session.
- [ ] AC-002: A source identified by backend metadata as a sink monitor is excluded, while a non-monitor source with a monitor-like name and non-monitor virtual endpoints are retained.
- [ ] AC-003: Two successful empty responses yield a successful empty result. If just one direction is empty, discovery returns the endpoints from the other direction.
- [ ] AC-004: An unsupported operating system, a missing executable, an inaccessible service, and invalid JSON or an invalid response shape are reported as distinguishable failures without fallback.
- [ ] AC-005: If either query fails, discovery returns an error and no endpoints, even if the other query succeeded.
- [ ] AC-006: Cancellation or deadline expiry interrupts discovery and returns an error without endpoints.
- [ ] AC-007: On Linux with PipeWire and `pipewire-pulse`, a manual smoke check confirms that discovery matches the session's `pactl` sink and source listings after excluding sink monitors.

## Constraints

- Follow the instructions defined in [AGENTS.md](../../AGENTS.md).
- The initial backend requires `pactl` with JSON output support and a reachable `pipewire-pulse` service in the current audio session.
- Discovery must be read-only. It must not modify device settings or configure or start audio services itself.
- Keep backend integration behind the audio layer. A plugin system is not required for the initial release.

## References

- [AGENTS.md](../../AGENTS.md)
- [SPEC-001 — Project bootstrap](spec-001-project-bootstrap.md)
- [SPEC-003 — Audio device listing](spec-003-audio-device-listing.md)
