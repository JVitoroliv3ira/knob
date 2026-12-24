package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/JVitoroliv3ira/knob/internal/audio"
	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

// status is the state of the device query. Loading is the zero value, so a
// model that has not heard from the query yet starts there.
type status int

const (
	loading status = iota
	ready
	failed
)

// updateMsg carries an update of the device watch back to Update.
type updateMsg audio.Update

// Actions are the changes the interface asks for. Each one waits for an answer,
// so it runs in a command and not in Update.
type Actions struct {
	ChangeVolume func(id string, delta int) error
	SetMuted     func(id string, muted bool) error
	SetDefault   func(id string) error
	// SaveLanguage saves the choice seq. Its commands may end out of order, and
	// a higher number is a later choice.
	SaveLanguage func(seq int, lang i18n.Language) error
}

// model holds only state. The terminal's size, color support and background
// arrive as messages, and so do the device updates, so nothing here is read
// synchronously.
type model struct {
	size    size
	active  audio.Direction
	theme   theme
	lang    i18n.Language
	updates <-chan audio.Update

	status status
	// paused is set when an update failed while lists are on screen. The lists
	// stay, under a notice, until the next list arrives.
	paused bool
	err    error
	// outputs and inputs keep the selection of each tab, so it survives a
	// switch of tab, a resize and the size notice.
	outputs, inputs list

	actions Actions
	// volumes and mutes hold the changes in progress, by device ID.
	volumes  map[string]volumeChange
	mutes    map[string]request[bool]
	defaults map[audio.Direction]request[string]
	// commandSeq numbers the commands of every kind, so a message of an older
	// command is recognized. It only grows.
	commandSeq int
	// languageSeq is the number of the last save of the language, and
	// languagePending is set until its answer arrives.
	languageSeq     int
	languagePending bool
	// actionErr is the failure of the last change, or of the reading of the
	// settings at the start. It stays until the next key.
	actionErr actionFailure
}

// New returns the initial model of the interface. It opens on Outputs, shows
// each update read from updates, and asks actions for the changes. Without
// options, its texts are in English.
func New(updates <-chan audio.Update, actions Actions, opts ...Option) tea.Model {
	m := model{active: audio.Output, updates: updates, actions: actions}
	for _, opt := range opts {
		opt(&m)
	}
	return m
}

// Option changes the initial model that New returns.
type Option func(*model)

// WithLanguage shows the texts in lang.
func WithLanguage(lang i18n.Language) Option {
	return func(m *model) { m.lang = lang }
}

// WithSettingsErr shows why the saved settings could not be read, until the
// first key. A nil err shows nothing.
func WithSettingsErr(err error) Option {
	return func(m *model) { m.actionErr = actionFailure{action: actionLoadSettings, err: err} }
}

// text returns the text id in the language of the interface.
func (m model) text(id string) string {
	return i18n.Message(m.lang, id, nil)
}

// Init asks the terminal for its background color and waits for the first
// update. Both answers arrive as messages, so the screen does not wait for
// either.
func (m model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, nextUpdate(m.updates))
}

// nextUpdate waits for the next update in a command, so Update does not block.
// A closed channel ends the wait without a message.
func nextUpdate(updates <-chan audio.Update) tea.Cmd {
	return func() tea.Msg {
		update, ok := <-updates
		if !ok {
			return nil
		}
		return updateMsg(update)
	}
}

// Update records the terminal's size, color support and background, the
// device updates and keys. Each update asks for the next one. Other messages
// change nothing.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = size{width: msg.Width, height: msg.Height}
	case tea.ColorProfileMsg:
		// ASCII has no color, so nothing is painted with it.
		m.theme.colors = msg.Profile > colorprofile.ASCII
	case tea.BackgroundColorMsg:
		m.theme = m.theme.detected(msg.IsDark())
	case updateMsg:
		var cmd tea.Cmd
		m, cmd = m.received(audio.Update(msg))
		return m, tea.Batch(cmd, nextUpdate(m.updates))
	case volumeDoneMsg:
		var cmd tea.Cmd
		m, cmd = m.volumeDone(msg)
		return m, cmd
	case volumeExpiredMsg:
		var cmd tea.Cmd
		m, cmd = m.volumeExpired(msg)
		return m, cmd
	case muteDoneMsg:
		var cmd tea.Cmd
		m, cmd = m.muteDone(msg)
		return m, cmd
	case muteExpiredMsg:
		var cmd tea.Cmd
		m, cmd = m.muteExpired(msg)
		return m, cmd
	case defaultDoneMsg:
		var cmd tea.Cmd
		m, cmd = m.defaultDone(msg)
		return m, cmd
	case defaultExpiredMsg:
		var cmd tea.Cmd
		m, cmd = m.defaultExpired(msg)
		return m, cmd
	case languageSavedMsg:
		return m.languageSaved(msg), nil
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// received applies an update. A list replaces the lists on screen, and the
// changes in progress follow it. A failure keeps the lists under a notice when
// they are shown, and otherwise becomes the failure screen.
func (m model) received(update audio.Update) (model, tea.Cmd) {
	if update.Err != nil {
		return m.failed(update.Err), nil
	}
	outputs, inputs := splitDevices(update.Devices)
	m.status, m.paused, m.err = ready, false, nil
	m.outputs, m.inputs = m.outputs.updated(outputs), m.inputs.updated(inputs)
	var cmd tea.Cmd
	m, cmd = m.settleAll()
	return m.settleMutes().settleDefaults(), cmd
}

// failed drops the changes in progress, because the volumes on screen can no
// longer be trusted.
func (m model) failed(err error) model {
	m.volumes, m.mutes, m.defaults = nil, nil, nil
	if m.status == ready {
		m.paused = true
		return m
	}
	m.status, m.err = failed, err
	return m
}

// splitDevices separates the devices by direction, keeping their order.
func splitDevices(devices []audio.Device) (outputs, inputs []audio.Device) {
	for _, d := range devices {
		if d.Direction == audio.Output {
			outputs = append(outputs, d)
		} else {
			inputs = append(inputs, d)
		}
	}
	return outputs, inputs
}

// handleKey quits on q and Ctrl+C, switches the theme on t and the tab on
// Tab, moves the selection on j and k, changes the volume on h and l, mutes on
// m, makes the default on d and switches the language on i. Tab does nothing
// while the notice replaces the tabs. Any key clears the notice of a failure.
func (m model) handleKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.actionErr = actionFailure{}
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "t":
		m.theme = m.theme.toggled()
	case "tab":
		if m.size.fits() {
			m.active = other(m.active)
		}
	case "j":
		m = m.moved(1)
	case "k":
		m = m.moved(-1)
	case "h":
		return m.pressVolume(-volumeStep)
	case "l":
		return m.pressVolume(volumeStep)
	case "m":
		return m.pressMute()
	case "d":
		return m.pressDefault()
	case "i":
		return m.pressLanguage()
	}
	return m, nil
}

// moved moves the selection of the active tab. It does nothing while the
// devices are not listed or the notice replaces the screen.
func (m model) moved(delta int) model {
	if m.status != ready || !m.size.fits() {
		return m
	}
	return m.withList(m.active, m.listOf(m.active).moved(delta))
}

// selectedDevice returns the device under the selection of the active tab.
func (m model) selectedDevice() (audio.Device, bool) {
	l := m.listOf(m.active)
	if len(l.devices) == 0 {
		return audio.Device{}, false
	}
	return l.devices[l.selected], true
}

// listOf returns the list of the tab d.
func (m model) listOf(d audio.Direction) list {
	if d == audio.Output {
		return m.outputs
	}
	return m.inputs
}

// withList returns m with the list of the tab d replaced by l.
func (m model) withList(d audio.Direction, l list) model {
	if d == audio.Output {
		m.outputs = l
	} else {
		m.inputs = l
	}
	return m
}

func other(d audio.Direction) audio.Direction {
	if d == audio.Output {
		return audio.Input
	}
	return audio.Output
}
