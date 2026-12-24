package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

// languageSavedMsg reports the end of the command that saves the language.
type languageSavedMsg struct {
	seq int
	err error
}

// pressLanguage handles i, in any state. The language changes at once, because
// it does not depend on the choice being saved.
func (m model) pressLanguage() (tea.Model, tea.Cmd) {
	m.lang = m.lang.Other()
	m.commandSeq++
	m.languageSeq, m.languagePending = m.commandSeq, true
	return m, m.saveLanguage(m.languageSeq, m.lang)
}

// saveLanguage saves the choice in a command, so Update does not wait for the
// disk.
func (m model) saveLanguage(seq int, lang i18n.Language) tea.Cmd {
	save := m.actions.SaveLanguage
	return func() tea.Msg {
		return languageSavedMsg{seq: seq, err: save(seq, lang)}
	}
}

// languageSaved handles the end of a save. The number is compared with the one
// of the last save, and not with commandSeq, because a change of volume after
// it also raises commandSeq and would hide the failure.
func (m model) languageSaved(msg languageSavedMsg) model {
	if msg.seq != m.languageSeq {
		return m
	}
	m.languagePending = false
	if msg.err != nil {
		m.actionErr = actionFailure{action: actionSaveLanguage, err: msg.err}
	}
	return m
}

// UnsavedLanguage returns the choice of a finished program whose save has not
// answered yet, with its number. Bubble Tea does not wait for the commands when
// it quits, so whoever ran the program must save that choice.
func UnsavedLanguage(final tea.Model) (seq int, lang i18n.Language, ok bool) {
	m, isModel := final.(model)
	if !isModel || !m.languagePending {
		return 0, "", false
	}
	return m.languageSeq, m.lang, true
}
