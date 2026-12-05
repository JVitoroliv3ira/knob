# Task 002-2 — Audio discovery and verification

- **Plan:** [Audio Device Discovery Implementation Plan](../plans/plan-002-audio-device-discovery.md)
- **Spec:** [SPEC-002 — Audio device discovery](../specs/spec-002-audio-device-discovery.md)
- **Prerequisite:** [Task 002-1 — Audio device model and `pactl` response normalization](task-002-1-audio-device-model-and-pactl-normalization.md).

## Deliverable

Expose discovery with a single request budget and distinguishable failures. Follow the parent plan's global constraints.

**Files to create:** `internal/audio/discovery.go`, `internal/audio/pactl.go`, `internal/audio/discovery_test.go`.

**Interfaces:** Consumes `Device`, `Input`, `Output`, `ErrInvalidResponse`, and `decodePactlList(context.Context, []byte, Direction) ([]Device, error)`. Produces `func Discover(ctx context.Context) ([]Device, error)` and `ErrUnsupportedOS`, `ErrPactlNotFound`, and `ErrServiceUnavailable`. Keep `type pactlRunner func(context.Context, ...string) ([]byte, error)`, `func runPactl(ctx context.Context, args ...string) ([]byte, error)`, and `func discover(ctx context.Context, goos string, timeout time.Duration, run pactlRunner) ([]Device, error)` private.

## Steps

1. [ ] Write `TestDiscoverFreshListing`: verify both exact commands, sinks first, on two consecutive calls; changed responses change the devices. Write `TestDiscoverEmptyDirections`: both empty, only sinks, and only sources succeed with the expected counts and directions.
2. [ ] Write `TestDiscoverFailures`: non-Linux makes no calls and matches `ErrUnsupportedOS`; `exec.ErrNotFound` matches `ErrPactlNotFound`; command failure matches `ErrServiceUnavailable`; malformed output matches `ErrInvalidResponse`. Inject failures for each query, including sources after valid sinks. Assert nil devices and no retry or fallback.
3. [ ] Write `TestDiscoverCancellation` and `TestDiscoverDeadline`: pre-cancellation starts no commands; cancellation while reading sources returns `context.Canceled` and nil devices; a short overall budget returns `context.DeadlineExceeded` and nil devices. Confirm both queries receive the same deadline, bounded by an earlier caller deadline. Use channels and a watchdog instead of sleeps or elapsed-time assertions.
4. [ ] Run `go test ./internal/audio -run '^TestDiscover'`. Confirm Red: the functions and sentinels are undefined.
5. [ ] Implement `Discover` with `runtime.GOOS`, a 5-second timeout, and `runPactl`. Use one `context.WithTimeout` per request, and check for cancellation before and after commands, during decoding, and before returning. On Linux, execute the two commands via `exec.CommandContext(ctx, "pactl", args...).Output()` without a shell; preserve the session environment and set `LC_ALL=C`. Map missing executable, command failure, and invalid output to their classes; include query context in errors. Prefer context errors over command or decoder errors. Return nil devices on all failures.
6. [ ] Format, rerun the focused test command, and complete the [parent plan's validation](../plans/plan-002-audio-device-discovery.md#validation). Record AC-007 separately. Commit only if authorized.
