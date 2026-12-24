package audio

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/text/language"
)

// fakeSend is a batch the fake stream sends, at a time measured from the start
// of its opening.
type fakeSend struct {
	at    time.Duration
	batch string
}

// fakeOpening is one opening of the fake stream. At endAt it returns end, or,
// when end is nil, it waits for its context like a live command.
type fakeOpening struct {
	sends []fakeSend
	endAt time.Duration
	end   error
}

// fakeStream is a streamFunc that plays its openings in order. It records when
// each opening started and whether the stream has returned.
type fakeStream struct {
	openings []fakeOpening

	mu       sync.Mutex
	opened   []time.Duration
	start    time.Time
	returned bool
}

func newFakeStream(openings ...fakeOpening) *fakeStream {
	return &fakeStream{openings: openings, start: time.Now()}
}

func (f *fakeStream) stream(ctx context.Context, batches chan<- []byte) error {
	defer func() {
		f.mu.Lock()
		f.returned = true
		f.mu.Unlock()
	}()
	index := f.begin()
	if index >= len(f.openings) {
		<-ctx.Done()
		return ctx.Err()
	}
	opening := f.openings[index]
	began := time.Now()
	for _, send := range opening.sends {
		if !pauseUntil(ctx, began.Add(send.at)) {
			return ctx.Err()
		}
		select {
		case batches <- []byte(send.batch):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if opening.end == nil {
		<-ctx.Done()
		return ctx.Err()
	}
	if !pauseUntil(ctx, began.Add(opening.endAt)) {
		return ctx.Err()
	}
	return opening.end
}

// begin records an opening and returns its index.
func (f *fakeStream) begin() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened = append(f.opened, time.Since(f.start))
	return len(f.opened) - 1
}

// openedAt returns when each opening started, relative to the fake's start.
func (f *fakeStream) openedAt() []time.Duration {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Duration(nil), f.opened...)
}

func (f *fakeStream) hasReturned() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.returned
}

// pauseUntil waits until the given time, or until ctx ends. It reports whether
// the time was reached.
func pauseUntil(ctx context.Context, at time.Time) bool {
	timer := time.NewTimer(time.Until(at))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// volumeValues returns the members of a node's first Props entry for a linear
// volume.
func volumeValues(volume float64) string {
	return fmt.Sprintf(`"mute":false,"channelVolumes":[%g]`, volume)
}

func sinkWith(id int, name string, volume float64) string {
	return nodeJSON(id, "Audio/Sink", name, name, "", volumeValues(volume))
}

func sourceWith(id int, name string) string {
	return nodeJSON(id, "Audio/Source", name, name, "", okValues)
}

func batchText(objects ...string) string {
	return string(dumpJSON(objects...))
}

// percentOf is the volume shown for a linear PipeWire volume.
func percentOf(volume float64) int {
	return int(math.Round(math.Cbrt(volume) * 100))
}

// next returns the next update, and fails if none comes within limit.
func next(t *testing.T, updates <-chan Update, limit time.Duration) Update {
	t.Helper()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case update, ok := <-updates:
		if !ok {
			t.Fatal("channel closed, want an update")
		}
		return update
	case <-timer.C:
		t.Fatalf("no update within %v", limit)
	}
	return Update{}
}

// quiet fails if an update comes within limit.
func quiet(t *testing.T, updates <-chan Update, limit time.Duration) {
	t.Helper()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case update, ok := <-updates:
		t.Fatalf("unexpected update %+v (open=%t)", update, ok)
	case <-timer.C:
	}
}

// closedAfterCancel reads what is left until the channel closes. Device lists
// may still arrive, but no failure may.
func closedAfterCancel(t *testing.T, updates <-chan Update) {
	t.Helper()
	for update := range updates {
		if update.Err != nil {
			t.Fatalf("failure %v delivered after cancel", update.Err)
		}
	}
}

// checkElapsed compares the time since start with want.
func checkElapsed(t *testing.T, start time.Time, want time.Duration) {
	t.Helper()
	if got := time.Since(start); got != want {
		t.Errorf("elapsed = %v, want %v", got, want)
	}
}

func checkNames(t *testing.T, devices []Device, want ...string) {
	t.Helper()
	var got []string
	for _, d := range devices {
		got = append(got, d.Name)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestWatchFirstListAfterGrouping(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream(fakeOpening{sends: []fakeSend{
			{at: 0, batch: batchText(sinkWith(1, "b", 1), sourceWith(2, "a"))},
		}})
		ctx, cancel := context.WithCancel(t.Context())
		updates := watch(ctx, language.Tag{}, f.stream)

		start := time.Now()
		update := next(t, updates, time.Second)
		checkElapsed(t, start, 100*time.Millisecond)
		checkNames(t, update.Devices, "b", "a")

		cancel()
		closedAfterCancel(t, updates)
	})
}

func TestWatchGroupsChangesWithinWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream(fakeOpening{sends: []fakeSend{
			{at: 0, batch: batchText(sinkWith(1, "a", 0.125))},
			{at: 20 * time.Millisecond, batch: batchText(sinkWith(1, "a", 0.216))},
			{at: 40 * time.Millisecond, batch: batchText(sinkWith(1, "a", 0.343))},
		}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		update := next(t, updates, time.Second)
		if got := *update.Devices[0].Volume; got != percentOf(0.343) {
			t.Errorf("volume = %d, want the last one, %d", got, percentOf(0.343))
		}
		quiet(t, updates, time.Second)
	})
}

func TestWatchKeepsSendingDuringContinuousChanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var sends []fakeSend
		var last float64
		for i := range 34 {
			last = 0.001 * float64(i+1)
			sends = append(sends, fakeSend{
				at:    time.Duration(i) * 30 * time.Millisecond,
				batch: batchText(sinkWith(1, "a", last)),
			})
		}
		f := newFakeStream(fakeOpening{sends: sends})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		var count int
		var final Update
		for {
			update := next(t, updates, 500*time.Millisecond)
			count++
			final = update
			if final.Devices[0].Volume != nil && *final.Devices[0].Volume == percentOf(last) {
				break
			}
		}
		if count < 5 {
			t.Errorf("got %d updates during the sequence, want several", count)
		}
	})
}

func TestWatchIgnoresUnchangedState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream(fakeOpening{sends: []fakeSend{
			{at: 0, batch: batchText(sinkWith(1, "a", 1))},
			{at: 200 * time.Millisecond, batch: batchText(clientJSON(7))},
			{at: 300 * time.Millisecond, batch: batchText(sinkWith(1, "a", 1))},
		}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		next(t, updates, time.Second)
		quiet(t, updates, time.Second)
	})
}

// TestWatchKeepsNewestUnread checks that a reader that does not read keeps
// only the newest list, not one per change.
func TestWatchKeepsNewestUnread(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream(fakeOpening{sends: []fakeSend{
			{at: 0, batch: batchText(sinkWith(1, "a", 0.125))},
			{at: 200 * time.Millisecond, batch: batchText(sinkWith(1, "a", 0.216))},
			{at: 400 * time.Millisecond, batch: batchText(sinkWith(1, "a", 0.343))},
		}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		time.Sleep(time.Second)
		update := next(t, updates, time.Second)
		if got := *update.Devices[0].Volume; got != percentOf(0.343) {
			t.Errorf("volume = %d, want the newest, %d", got, percentOf(0.343))
		}
		quiet(t, updates, time.Second)
	})
}

// TestWatchTransientState checks that an unreadable state is not a failure
// until it lasts a second.
func TestWatchTransientState(t *testing.T) {
	tests := []struct {
		name    string
		sends   []fakeSend
		wantErr error
		wantAt  time.Duration
	}{
		{
			name: "repeated name corrected after half a second is not a failure",
			sends: []fakeSend{
				{at: 0, batch: batchText(sinkWith(1, "dup", 1), sinkWith(2, "dup", 1))},
				{at: 500 * time.Millisecond, batch: batchText(removalJSON(2))},
			},
			wantAt: 600 * time.Millisecond,
		},
		{
			name: "repeated name never corrected fails a second after the reading",
			sends: []fakeSend{
				{at: 0, batch: batchText(sinkWith(1, "dup", 1), sinkWith(2, "dup", 1))},
			},
			wantErr: ErrInvalidResponse,
			wantAt:  1100 * time.Millisecond,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newFakeStream(fakeOpening{sends: tt.sends})
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				updates := watch(ctx, language.Tag{}, f.stream)

				start := time.Now()
				update := next(t, updates, 2*time.Second)
				checkElapsed(t, start, tt.wantAt)
				if !errors.Is(update.Err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", update.Err, tt.wantErr)
				}
			})
		})
	}
}

// TestWatchNoFirstList checks that a stream that never sends a batch times out
// after the first-list window.
func TestWatchNoFirstList(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		start := time.Now()
		update := next(t, updates, 5*time.Second)
		checkElapsed(t, start, 4*time.Second)
		if !errors.Is(update.Err, ErrTimeout) {
			t.Errorf("error = %v, want %v", update.Err, ErrTimeout)
		}
	})
}

// TestWatchSilenceAfterFirstList checks that a quiet stream after the first
// list neither sends anything nor opens the stream again.
func TestWatchSilenceAfterFirstList(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream(fakeOpening{sends: []fakeSend{
			{at: 0, batch: batchText(sinkWith(1, "a", 1))},
		}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		next(t, updates, time.Second)
		quiet(t, updates, time.Hour)
		if got := len(f.openedAt()); got != 1 {
			t.Errorf("stream opened %d times, want 1", got)
		}
	})
}

// TestWatchMalformedBatch checks that a batch that is not a JSON array fails
// the session at once.
func TestWatchMalformedBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream(fakeOpening{sends: []fakeSend{{at: 0, batch: `{}`}}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		start := time.Now()
		update := next(t, updates, time.Second)
		checkElapsed(t, start, 0)
		if !errors.Is(update.Err, ErrInvalidResponse) {
			t.Errorf("error = %v, want %v", update.Err, ErrInvalidResponse)
		}
	})
}

// TestWatchStreamFailure checks that a failed stream is reported without
// devices, and that it is opened again two seconds after it returned.
func TestWatchStreamFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cause := errors.New("service stopped")
		f := newFakeStream(fakeOpening{
			sends: []fakeSend{{at: 0, batch: batchText(sinkWith(1, "a", 1))}},
			endAt: time.Second,
			end:   cause,
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		next(t, updates, time.Second)
		failure := next(t, updates, 2*time.Second)
		if failure.Devices != nil || !errors.Is(failure.Err, cause) {
			t.Fatalf("update = %+v, want the cause with no devices", failure)
		}
		// The reopening is due at the same instant as this sleep ends, so wait
		// until every goroutine of the bubble has settled.
		time.Sleep(2 * time.Second)
		synctest.Wait()
		opened := f.openedAt()
		if len(opened) != 2 || opened[1]-opened[0] != 3*time.Second {
			t.Errorf("openings at %v, want the second 3s after the first, which returned at 1s", opened)
		}
	})
}

// TestWatchConsecutiveFailures checks that two failures in a row, with
// different causes, are both delivered.
func TestWatchConsecutiveFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first, second := errors.New("first cause"), errors.New("second cause")
		f := newFakeStream(fakeOpening{end: first}, fakeOpening{end: second})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		if got := next(t, updates, time.Second); !errors.Is(got.Err, first) {
			t.Errorf("first error = %v, want %v", got.Err, first)
		}
		if got := next(t, updates, 3*time.Second); !errors.Is(got.Err, second) {
			t.Errorf("second error = %v, want %v", got.Err, second)
		}
	})
}

// TestWatchRecovery checks what the list looks like after a failure: it is
// always sent, and it holds only objects of the new session.
func TestWatchRecovery(t *testing.T) {
	tests := []struct {
		name      string
		second    string
		wantNames []string
	}{
		{
			name:      "same list as before is sent again",
			second:    batchText(sinkWith(1, "a", 1)),
			wantNames: []string{"a"},
		},
		{
			name:      "objects of the failed session are not kept",
			second:    batchText(removalJSON(1)),
			wantNames: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newFakeStream(
					fakeOpening{
						sends: []fakeSend{{at: 0, batch: batchText(sinkWith(1, "a", 1))}},
						endAt: time.Second,
						end:   errors.New("restarting"),
					},
					fakeOpening{sends: []fakeSend{{at: 0, batch: tt.second}}},
				)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				updates := watch(ctx, language.Tag{}, f.stream)

				next(t, updates, time.Second)
				next(t, updates, time.Second)
				recovered := next(t, updates, 3*time.Second)
				if recovered.Err != nil {
					t.Fatalf("recovered list has error %v", recovered.Err)
				}
				checkNames(t, recovered.Devices, tt.wantNames...)
			})
		})
	}
}

func TestWatchStops(t *testing.T) {
	t.Run("cancel during the first list closes without failure", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			f := newFakeStream(fakeOpening{sends: []fakeSend{{at: 0, batch: batchText(sinkWith(1, "a", 1))}}})
			ctx, cancel := context.WithCancel(t.Context())
			updates := watch(ctx, language.Tag{}, f.stream)

			time.Sleep(50 * time.Millisecond)
			cancel()
			closedAfterCancel(t, updates)
			if !f.hasReturned() {
				t.Error("channel closed before the stream returned")
			}
		})
	})

	t.Run("cancel with a list not read closes", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			f := newFakeStream(fakeOpening{sends: []fakeSend{{at: 0, batch: batchText(sinkWith(1, "a", 1))}}})
			ctx, cancel := context.WithCancel(t.Context())
			updates := watch(ctx, language.Tag{}, f.stream)

			time.Sleep(200 * time.Millisecond)
			cancel()
			closedAfterCancel(t, updates)
			if !f.hasReturned() {
				t.Error("channel closed before the stream returned")
			}
		})
	})

	t.Run("cancel during the two-second wait closes at once", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			f := newFakeStream(fakeOpening{end: errors.New("down")})
			ctx, cancel := context.WithCancel(t.Context())
			updates := watch(ctx, language.Tag{}, f.stream)

			next(t, updates, time.Second)
			time.Sleep(time.Second)
			start := time.Now()
			cancel()
			closedAfterCancel(t, updates)
			checkElapsed(t, start, 0)
			if got := len(f.openedAt()); got != 1 {
				t.Errorf("stream opened %d times, want 1", got)
			}
		})
	})
}

// TestWatchEmptyListIsNotFailure checks that a stream with no devices at all
// gives an empty list, as the first list.
func TestWatchEmptyListIsNotFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeStream(fakeOpening{sends: []fakeSend{{at: 0, batch: `[]`}}})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		updates := watch(ctx, language.Tag{}, f.stream)

		update := next(t, updates, time.Second)
		if update.Err != nil || len(update.Devices) != 0 {
			t.Fatalf("update = %+v, want an empty list", update)
		}
	})
}
