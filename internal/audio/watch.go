package audio

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"golang.org/x/text/language"
)

// Times of the watch, as the plan of this feature sets them.
const (
	// groupWindow joins the changes that arrive close together into one list.
	// It counts from the first change, so a steady flow still produces lists.
	groupWindow = 100 * time.Millisecond
	// invalidWindow lets a state that cannot be read be corrected by the next
	// change. A state that stays unreadable for this long is a failure.
	invalidWindow = time.Second
	// firstWindow bounds the wait for the first list. With the one second to
	// stop the command, it stays within the 5 seconds of RF-012.
	firstWindow = 4 * time.Second
	// retryDelay separates one opening of the stream from the failure before it.
	retryDelay = 2 * time.Second
)

// Update is the current device list or the failure that prevents reading it.
type Update struct {
	Devices []Device
	Err     error
}

// Watch reports the devices now and after every change, until ctx ends. A
// failure is reported as an Update with Err, and the stream is opened again
// after a short delay. The channel closes only after everything Watch started
// has stopped.
func Watch(ctx context.Context, lang language.Tag) <-chan Update {
	return watch(ctx, lang, streamPipeWire)
}

// streamFunc is the source of batches. It must return once ctx ends, and the
// error it returns is the reason the stream ended.
type streamFunc func(ctx context.Context, batches chan<- []byte) error

// watch runs stream under supervision and returns the updates it produces.
func watch(ctx context.Context, lang language.Tag, stream streamFunc) <-chan Update {
	out := make(chan Update)
	latest := make(chan Update)
	go func() {
		defer close(out)
		relayLatest(ctx, latest, out)
	}()
	go func() {
		defer close(latest)
		supervise(ctx, lang, stream, latest)
	}()
	return out
}

// supervise opens the stream once per session, and again after each failure,
// until ctx ends. Every session starts from an empty state.
func supervise(ctx context.Context, lang language.Tag, stream streamFunc, updates chan<- Update) {
	for {
		failure := newSession(lang).run(ctx, stream, updates)
		if ctx.Err() != nil {
			return
		}
		updates <- Update{Err: failure}
		if !pause(ctx, retryDelay) {
			return
		}
	}
}

// relayLatest passes updates to out. While the reader is not ready, an update
// not yet passed is replaced by a newer one, so a slow reader gets the latest
// state. After ctx ends nothing more is passed, but in is still read until it
// closes, so the producer never blocks.
func relayLatest(ctx context.Context, in <-chan Update, out chan<- Update) {
	var pending *Update
	done := ctx.Done()
	stopped := false
	for {
		var send chan<- Update
		var next Update
		if pending != nil && !stopped {
			send, next = out, *pending
		}
		select {
		case update, ok := <-in:
			if !ok {
				return
			}
			if !stopped {
				pending = &update
			}
		case send <- next:
			pending = nil
		case <-done:
			stopped, pending, done = true, nil, nil
		}
	}
}

// session is one opening of the stream and the state it builds.
type session struct {
	lang       language.Tag
	state      objectState
	batches    chan []byte
	streamErr  chan error
	streamDone bool

	// group joins changes into one list, invalid waits for an unreadable state
	// to be corrected, and first bounds the wait for the first list.
	group, invalid, first alarm
	invalidErr            error

	// queued is the last list sent to the reader in this session.
	queued    []Device
	hasQueued bool
}

func newSession(lang language.Tag) *session {
	return &session{
		lang:      lang,
		state:     objectState{},
		batches:   make(chan []byte),
		streamErr: make(chan error, 1),
	}
}

// run reads one opening of the stream and returns its failure. It returns nil
// when ctx ends first. In both cases the stream has returned before run does,
// so no process outlives the session.
func (s *session) run(ctx context.Context, stream streamFunc, updates chan<- Update) error {
	running, stop := context.WithCancel(ctx)
	defer stop()
	go func() { s.streamErr <- stream(running, s.batches) }()
	s.first.arm(firstWindow)
	defer s.stopAlarms()

	failure := s.loop(ctx, updates)
	stop()
	if !s.streamDone {
		s.awaitStream()
	}
	if ctx.Err() != nil {
		return nil
	}
	return failure
}

// loop handles the batches, the timers and the end of the stream until one of
// them ends the session. It returns the failure, or nil when ctx ends.
func (s *session) loop(ctx context.Context, updates chan<- Update) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-s.streamErr:
			s.streamDone = true
			return endError(err)
		case raw := <-s.batches:
			if err := s.receive(raw); err != nil {
				return err
			}
		case <-s.group.ch():
			s.group.clear()
			s.interpret(updates)
		case <-s.invalid.ch():
			return s.invalidErr
		case <-s.first.ch():
			return fmt.Errorf("list devices: %w", ErrTimeout)
		}
	}
}

// receive applies a batch to the state. A malformed batch ends the session at
// once, because the batches after it cannot be trusted.
func (s *session) receive(raw []byte) error {
	objects, err := decodeBatch(raw)
	if err != nil {
		return err
	}
	if s.state.apply(objects) || !s.hasQueued {
		s.group.arm(groupWindow)
	}
	return nil
}

// interpret turns the state into a list and sends it, unless it equals the last
// list sent in this session. An unreadable state is only a failure if it
// lasts invalidWindow.
func (s *session) interpret(updates chan<- Update) {
	endpoints, err := s.state.endpoints()
	if err != nil {
		s.invalidErr = err
		s.invalid.arm(invalidWindow)
		return
	}
	s.invalid.clear()
	s.first.clear()

	devices := finishDevices(endpoints, s.lang)
	if s.hasQueued && reflect.DeepEqual(devices, s.queued) {
		return
	}
	s.queued, s.hasQueued = devices, true
	updates <- Update{Devices: devices}
}

// awaitStream waits for the stream to return. Batches it still sends are
// discarded, because the session no longer reads them.
func (s *session) awaitStream() {
	for {
		select {
		case <-s.batches:
		case err := <-s.streamErr:
			// The session stopped the stream itself, so its reason no longer matters.
			_ = err
			return
		}
	}
}

func (s *session) stopAlarms() {
	s.group.clear()
	s.invalid.clear()
	s.first.clear()
}

// endError gives the reason a stream ended. A stream that ends without an
// error is still a failure, because the command should have kept running.
func endError(err error) error {
	if err == nil {
		return fmt.Errorf("%w: stream ended", ErrServiceUnavailable)
	}
	return err
}

// pause waits for d, or until ctx ends. It reports whether the wait finished.
func pause(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// alarm is a timer that runs at most once at a time. Its channel is nil while
// it is not armed, so a select ignores it.
type alarm struct{ timer *time.Timer }

// arm starts the timer, unless it is already running.
func (a *alarm) arm(d time.Duration) {
	if a.timer == nil {
		a.timer = time.NewTimer(d)
	}
}

func (a *alarm) clear() {
	if a.timer != nil {
		a.timer.Stop()
		a.timer = nil
	}
}

func (a *alarm) ch() <-chan time.Time {
	if a.timer == nil {
		return nil
	}
	return a.timer.C
}
